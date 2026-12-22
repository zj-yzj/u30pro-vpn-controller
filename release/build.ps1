[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Go,
    [Parameter(Mandatory)][string]$JavaHome,
    [Parameter(Mandatory)][string]$AndroidJar,
    [Parameter(Mandatory)][string]$BuildTools,
    [Parameter(Mandatory)][string]$OutputDir,
    [Parameter(Mandatory)][string]$Keystore,
    [Parameter(Mandatory)][string]$KeystorePasswordFile,
    [Parameter(Mandatory)][string]$KeyAlias,
    [string]$ReuseRC2ControlAPK,
    [string]$Node = 'node'
)
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'verify-paths.ps1')
$root = Split-Path $PSScriptRoot -Parent
$version = '2.2.0-rc.2'
$coreSHA = 'bb9afbd48717f92d59e07da35fb694b83d40d6edb63eb9033c2ee4174137d195'
$utf8 = [Text.UTF8Encoding]::new($false)
function Checked([string]$Exe,[string[]]$Arguments) {
    & $Exe @Arguments
    if ($LASTEXITCODE -ne 0) { throw "Build command failed: $(Split-Path $Exe -Leaf) (exit $LASTEXITCODE)." }
}
function Put([string]$File,[string]$Text) { [IO.File]::WriteAllText($File,$Text.Replace("`r`n","`n"),$utf8) }
function Hash([string]$File) { (Get-FileHash -LiteralPath $File -Algorithm SHA256).Hash.ToLowerInvariant() }
$out = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputDir)
if ($out.TrimEnd('\','/') -eq $root -or $out.StartsWith($root + [IO.Path]::DirectorySeparatorChar,[StringComparison]::OrdinalIgnoreCase)) {
    throw 'Release output must be outside the source checkout to prevent publishing build products or signing data.'
}
New-Item -ItemType Directory -Path $out -Force | Out-Null
if (Get-ChildItem -LiteralPath $out -Force | Select-Object -First 1) { throw 'OutputDir must be empty; use a fresh destination.' }
Checked $Node @('--test',(Join-Path $PSScriptRoot 'version.test.mjs'))
$work = Join-Path $out 'work'
$stage = Join-Path $work 'module'
$payload = Join-Path $stage 'payload'
New-Item -ItemType Directory -Path $payload -Force | Out-Null
$previous = @{}
foreach ($name in @('GOOS','GOARCH','CGO_ENABLED')) { $previous[$name] = [Environment]::GetEnvironmentVariable($name) }
Push-Location (Join-Path $root 'web-manager')
try {
    $env:GOOS='linux'; $env:GOARCH='arm64'; $env:CGO_ENABLED='0'
    foreach ($pair in @(@('u30setup','u30setup'),@('webctl','webctl'),@('webbridge','nativebridge'))) {
        $destination = if ($pair[0] -eq 'u30setup') { Join-Path $stage $pair[0] } else { Join-Path $payload $pair[0] }
        Checked $Go @('build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',$destination,('./cmd/' + $pair[1]))
    }
} finally {
    Pop-Location
    foreach ($name in $previous.Keys) { [Environment]::SetEnvironmentVariable($name,$previous[$name]) }
}
$nativeOut=Join-Path $work 'native'
& (Join-Path $root 'native-manager/build.ps1') -JavaHome $JavaHome -AndroidJar $AndroidJar -BuildTools $BuildTools -OutputDir $nativeOut -Keystore $Keystore -KeystorePasswordFile $KeystorePasswordFile -KeyAlias $KeyAlias
if (!$?) { throw 'Control APK build failed.' }
# A metadata-only rebuild can keep the exact public RC2 controller. Never
# substitute an arbitrary APK or silently use a different signing identity.
$controller = Join-Path $nativeOut 'U30ProVPN.apk'
if ($ReuseRC2ControlAPK) {
    $pinnedAPK = 'fad88735e4d86f1ef1544207d1f6d91f3d7df1f420f00e0f1becbcc38fbcf316'
    $controller = Join-Path $payload 'U30ProVPN.apk'
    Copy-Item -LiteralPath $ReuseRC2ControlAPK -Destination $controller
    if ($version -cne '2.2.0-rc.2' -or (Hash $controller) -cne $pinnedAPK) {
        throw 'Only the original signed RC2 controller can be reused.'
    }
    $priorSignature = & (Join-Path $JavaHome 'bin/java') -jar (Join-Path $BuildTools 'lib/apksigner.jar') verify --print-certs $controller
    if ($LASTEXITCODE -or (Get-SigningCertificateDigest $priorSignature) -cne (Get-SigningCertificateDigest @(Get-Content -LiteralPath (Join-Path $nativeOut 'signature-verification.txt')))) {
        throw 'The reused controller must have the current signing identity.'
    }
    # Reject reuse if the manifest, resources or code changed. ZIP timestamps
    # and signature blocks need not match the output of the fresh build.
    $rebuilt = [IO.Compression.ZipFile]::OpenRead((Join-Path $nativeOut 'U30ProVPN.apk'))
    $prior = [IO.Compression.ZipFile]::OpenRead($controller)
    try {
        foreach ($pkg in @($prior,$rebuilt)) {
            $entries=@($pkg.Entries | Where-Object { $_.FullName -cnotmatch '^META-INF/' } | ForEach-Object FullName | Sort-Object)
            if (($entries -join ',') -cne 'AndroidManifest.xml,classes.dex,resources.arsc') { throw 'Unexpected controller contents.' }
        }
        foreach ($item in $entries) {
            $a=$prior.GetEntry($item).Open()
            $b=$rebuilt.GetEntry($item).Open()
            try {
                if ((Get-FileHash -InputStream $a -Algorithm SHA256).Hash -cne (Get-FileHash -InputStream $b -Algorithm SHA256).Hash) {
                    throw "Controller payload changed: $item"
                }
            } finally { $a.Dispose(); $b.Dispose() }
        }
    } finally { $prior.Dispose(); $rebuilt.Dispose() }
} else {
    Copy-Item -LiteralPath $controller -Destination $payload
}
Checked $Node @((Join-Path $root 'web-manager/ui/assemble.mjs'),'--out',(Join-Path $work 'web-ui'))
$uiBuild = Get-Content -LiteralPath (Join-Path $work 'web-ui/build-manifest.json') -Raw | ConvertFrom-Json
if ($uiBuild.version -cne $version) { throw 'Web plugin version mismatch.' }
Copy-Item -LiteralPath (Join-Path $work 'web-ui/U30ProVPN.txt') -Destination $payload
foreach ($name in 'config-rule.yaml','config-global.yaml') {
    Copy-Item -LiteralPath (Join-Path $root "web-manager/device/$name") -Destination $payload
}
$ruleDir = Join-Path $payload 'rules'
New-Item -ItemType Directory -Path $ruleDir | Out-Null
$rules = Get-Content -LiteralPath (Join-Path $PSScriptRoot 'rules.json') -Raw | ConvertFrom-Json -AsHashtable
foreach ($name in 'cn-domain.mrs','cn-ip.mrs','private-domain.mrs') {
    $file = Join-Path $root "web-manager/device/rules/$name"
    if ((Hash $file) -cne $rules[$name]) { throw "Rule digest mismatch: $name" }
    Copy-Item -LiteralPath $file -Destination $ruleDir
}
Copy-Item -LiteralPath (Join-Path $root 'gateway/reference/control.sh') -Destination $payload
Checked $Node @((Join-Path $PSScriptRoot 'package.mjs'),'--render',$payload,$coreSHA)
foreach ($file in @('customize.sh','service.sh','action.sh','uninstall.sh')) {
    Put (Join-Path $stage $file) ([IO.File]::ReadAllText((Join-Path $PSScriptRoot ('module/' + $file))))
}
Put (Join-Path $stage 'module.prop') ([IO.File]::ReadAllText((Join-Path $PSScriptRoot 'module/module.prop.in')).Replace('@@VERSION@@',$version))
$licenses=Join-Path $stage 'licenses'
New-Item -ItemType Directory -Path $licenses -Force | Out-Null
Copy-Item -LiteralPath (Join-Path $root 'LICENSE') -Destination (Join-Path $licenses 'PROJECT-LICENSE')
Copy-Item -LiteralPath (Join-Path $root 'THIRD_PARTY_NOTICES.md') -Destination $licenses
Copy-Item -LiteralPath (Join-Path $root 'third_party/licenses/APACHE-2.0.txt') -Destination $licenses
Copy-Item -LiteralPath (Join-Path $root 'third_party/licenses/go') -Destination $licenses -Recurse
Copy-Item -LiteralPath (Join-Path $root 'third_party/licenses/yaml.v3') -Destination $licenses -Recurse
New-Item -ItemType Directory -Path (Join-Path $licenses 'meta-rules-dat') | Out-Null
Copy-Item -LiteralPath (Join-Path $root 'third_party/licenses/meta-rules-dat/LICENSE') -Destination (Join-Path $licenses 'meta-rules-dat/LICENSE')
Copy-Item -LiteralPath (Join-Path $root 'web-manager/ui/FORGE-LICENSE.txt') -Destination $licenses
$zip = Join-Path $out "U30ProVPN-$version-Magisk.zip"
Checked $Node @((Join-Path $PSScriptRoot 'package.mjs'),$stage,$zip)
$installerOut=Join-Path $work 'installer'
& (Join-Path $root 'installer-app/build.ps1') -JavaHome $JavaHome -AndroidJar $AndroidJar -BuildTools $BuildTools -OutputDir $installerOut -ModuleZip $zip -Keystore $Keystore -KeystorePasswordFile $KeystorePasswordFile -KeyAlias $KeyAlias
if (!$?) { throw 'Installer APK build failed.' }
$apk=Join-Path $out "U30ProVPN-$version-Installer.apk"
Copy-Item -LiteralPath (Join-Path $installerOut 'U30ProVPNInstaller.apk') -Destination $apk
Copy-Item -LiteralPath (Join-Path $payload 'U30ProVPN.txt') -Destination $out
$nativeCert=Get-SigningCertificateDigest @(Get-Content -LiteralPath (Join-Path $nativeOut 'signature-verification.txt'))
$installerCert=Get-SigningCertificateDigest @(Get-Content -LiteralPath (Join-Path $installerOut 'signature-verification.txt'))
if ($installerCert -cne $nativeCert) { throw 'Installer and control APK signing certificates differ.' }
# Preserve full signer diagnostics in work/ only. The public file contains no subject fields.
Put (Join-Path $out 'APK-CERTIFICATE.txt') ("Signer #1 certificate SHA-256 digest: $nativeCert" + [char]10)
$commit = & git -C $root rev-parse HEAD
if ($LASTEXITCODE -ne 0) { throw 'Source commit unavailable.' }
$dirty = !!(& git -C $root status --porcelain)
$goVersion = & $Go version
$assets=@(Get-ChildItem -LiteralPath $out -File | Sort-Object Name | ForEach-Object {
    [ordered]@{file=$_.Name;bytes=$_.Length;sha256=(Hash $_.FullName)}
})
$report=[ordered]@{
    schema=1;version=$version;sourceRepository='https://github.com/zj-yzj/u30pro-vpn-controller';sourceCommit=$commit.Trim();sourceDirty=$dirty
    moduleId='codex_u30pro_vpn';magiskMinimum=28100
    signingCertificateSHA256=$nativeCert
    webPluginBadge=$uiBuild.badge
    controlApkSHA256=(Hash (Join-Path $payload 'U30ProVPN.apk'))
    profile=[ordered]@{model='MU5358';device='MU5358';firmware='U30ProV1.0.0B23';abi='arm64-v8a';api=35;selinux='Permissive'}
    initialState='VPN OFF; empty on fresh install, global mode and saved nodes on upgrade';freshInstallOnly=$false
    upgradeFrom=@('1.3.0');upgradeRequiresStoppedVPN=$true
    upgradeSourceManifestSHA256='0769e6e6f4a14814766523471db872a395502f0fdaa3ef8c6ca38163ac7b46fb'
    configSHA256=[ordered]@{
        'config-rule.yaml'=(Hash (Join-Path $payload 'config-rule.yaml'))
        'config-global.yaml'=(Hash (Join-Path $payload 'config-global.yaml'))
    }
    ruleSHA256=$rules
    core=[ordered]@{bundled=$false;version='1.19.32';url='https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz';gzipBytes=21866463;gzipSHA256='42b1f2be8702484d3ae6238daab392622f54bd0d264966700f1f28f52596e326';bytes=64045272;sha256=$coreSHA}
    validation='Host tests/build/signatures/asset integrity; fresh install and upgrade not verified on hardware.'
    go=$goVersion;assets=$assets
}
Put (Join-Path $out 'release-manifest.json') (($report | ConvertTo-Json -Depth 8) + "`n")
$sums=@(Get-ChildItem -LiteralPath $out -File | Sort-Object Name | ForEach-Object { (Hash $_.FullName) + '  ' + $_.Name })
Put (Join-Path $out 'SHA256SUMS') (($sums -join "`n") + "`n")
Write-Output "RELEASE_BUILD_OK: $version (sourceDirty=$dirty); only the six top-level assets are intended for upload."
