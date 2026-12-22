[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Assets,
    [ValidatePattern('^[0-9a-fA-F]{64}$')]
    [string]$ExpectedCertificateSHA256='7286366e8cdab74178aa8d40f0254ca3287802925c8f95cc9c89aa228802b05f'
)
$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot 'verify-paths.ps1')
Add-Type -AssemblyName System.IO.Compression
function Digest([byte[]]$Bytes) { [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($Bytes)).ToLowerInvariant() }
function EntryBytes($Entry) {
    if (!$Entry -or $Entry.Length -gt 128MB) { throw 'Missing or oversized ZIP entry.' }
    $stream=$Entry.Open(); $memory=[IO.MemoryStream]::new()
    try { $stream.CopyTo($memory); return ,$memory.ToArray() } finally { $stream.Dispose(); $memory.Dispose() }
}
$assetsRoot=(Resolve-Path -LiteralPath $Assets).Path
$report=Get-Content -LiteralPath (Join-Path $assetsRoot 'release-manifest.json') -Raw | ConvertFrom-Json
$version='2.2.0-rc.2'
if ($report.sourceDirty -or $report.version -cne $version -or $report.core.bundled -or
    $report.freshInstallOnly -ne $false -or $report.upgradeFrom.Count -ne 1 -or $report.upgradeFrom[0] -cne '1.3.0' -or
    $report.upgradeRequiresStoppedVPN -ne $true -or $report.upgradeSourceManifestSHA256 -cne '0769e6e6f4a14814766523471db872a395502f0fdaa3ef8c6ca38163ac7b46fb' -or
    $report.core.sha256 -cne 'bb9afbd48717f92d59e07da35fb694b83d40d6edb63eb9033c2ee4174137d195') { throw 'Unexpected release provenance.' }
[string[]]$payloadAssets=@("U30ProVPN-$version-Magisk.zip","U30ProVPN-$version-Installer.apk",'U30ProVPN.txt','APK-CERTIFICATE.txt')
$checksums=Read-ChecksumInventory @(Get-Content -LiteralPath (Join-Path $assetsRoot 'SHA256SUMS')) @($payloadAssets + 'release-manifest.json')
foreach ($name in $checksums.Keys) {
    $expected=$checksums[$name]
    $file=Join-Path $assetsRoot $name
    if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant() -ne $expected) { throw "Checksum mismatch: $name" }
}
$declared=[Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
foreach ($asset in $report.assets) {
    if (!$declared.Add($asset.file) -or $asset.file -notin $payloadAssets) { throw 'Invalid release asset record.' }
    $actual=Get-Item -LiteralPath (Join-Path $assetsRoot $asset.file)
    if ($actual.Length -ne $asset.bytes -or $asset.sha256 -cne $checksums[$asset.file]) { throw 'Release asset record mismatch.' }
}
if (!$declared.SetEquals($payloadAssets)) { throw 'Missing release asset records.' }
$certLines=@(Get-Content -LiteralPath (Join-Path $assetsRoot 'APK-CERTIFICATE.txt'))
$cert=Get-SigningCertificateDigest $certLines
if ($certLines.Count -ne 1 -or $cert -cne $report.signingCertificateSHA256 -or
    $cert -cne $ExpectedCertificateSHA256.ToLowerInvariant()) { throw 'Unexpected release certificate fingerprint.' }
$zipPath=Join-Path $assetsRoot ('U30ProVPN-' + $report.version + '-Magisk.zip')
$apkPath=Join-Path $assetsRoot ('U30ProVPN-' + $report.version + '-Installer.apk')
$zip=[IO.Compression.ZipFile]::OpenRead($zipPath)
$apk=[IO.Compression.ZipFile]::OpenRead($apkPath)
try {
    $names=@($zip.Entries | ForEach-Object FullName)
    if (($names | Select-Object -Unique).Count -ne $names.Count) { throw 'Duplicate module ZIP entry.' }
    foreach ($name in $names) {
        Assert-SafeRelativePath $name
        if ($name -match '(^|/)(mihomo|private-key.pem|state.json|provider.yaml)$') { throw 'Private or upstream core module entry.' }
    }
    $manifest=[Text.Encoding]::UTF8.GetString((EntryBytes ($zip.GetEntry('manifest.json')))) | ConvertFrom-Json
    if ($manifest.schema -ne 1 -or $manifest.version -ne $report.version -or $manifest.moduleId -ne $report.moduleId) { throw 'Manifest identity mismatch.' }
    if ($manifest.files.Count + 1 -ne $names.Count) { throw 'Module inventory mismatch.' }
    Assert-ManifestInventory $names @($manifest.files | ForEach-Object path)
    $approved=@('module.prop','customize.sh','service.sh','action.sh','uninstall.sh','u30setup',
        'payload/webctl','payload/webbridge','payload/U30ProVPN.apk','payload/U30ProVPN.txt',
        'payload/control.sh','payload/vpn-service.sh','payload/config-rule.yaml','payload/config-global.yaml',
        'payload/rules/cn-domain.mrs','payload/rules/cn-ip.mrs','payload/rules/private-domain.mrs',
        'licenses/PROJECT-LICENSE','licenses/THIRD_PARTY_NOTICES.md','licenses/FORGE-LICENSE.txt',
        'licenses/APACHE-2.0.txt','licenses/go/LICENSE','licenses/yaml.v3/LICENSE','licenses/yaml.v3/NOTICE',
        'licenses/meta-rules-dat/LICENSE')
    Assert-ManifestInventory $names $approved
    foreach ($record in $manifest.files) {
        $entry=$zip.GetEntry($record.path);$bytes=EntryBytes $entry
        if ($bytes.Length -ne $record.bytes -or (Digest $bytes) -ne $record.sha256) { throw ('Payload mismatch: ' + $record.path) }
        if ((($entry.ExternalAttributes -shr 16) -band 511) -ne $record.mode) { throw ('ZIP mode mismatch: ' + $record.path) }
    }
    foreach ($name in @('u30setup','payload/webctl','payload/webbridge')) {
        $bytes=EntryBytes ($zip.GetEntry($name))
        if ($bytes[0] -ne 127 -or [Text.Encoding]::ASCII.GetString($bytes,1,3) -ne 'ELF' -or $bytes[4] -ne 2 -or $bytes[18] -ne 183) { throw "Wrong executable target: $name" }
    }
    $embedded=EntryBytes ($apk.GetEntry('assets/u30pro-module.zip'))
    if ((Digest $embedded) -ne (Get-FileHash -LiteralPath $zipPath -Algorithm SHA256).Hash.ToLowerInvariant()) { throw 'Installer APK embeds a different ZIP.' }
    $plugin=EntryBytes ($zip.GetEntry('payload/U30ProVPN.txt'))
    if ((Digest $plugin) -ne (Get-FileHash -LiteralPath (Join-Path $assetsRoot 'U30ProVPN.txt') -Algorithm SHA256).Hash.ToLowerInvariant()) { throw 'Standalone plugin differs from module.' }
    $pluginText=[Text.Encoding]::UTF8.GetString($plugin)
    $badges=[regex]::Matches($pluginText,'<span class="ver-badge">([^<]*)</span>')
    if ($badges.Count -ne 1 -or $badges[0].Groups[1].Value -cne $report.webPluginBadge -or
        $report.webPluginBadge -cne 'v2.2 RC2' -or $pluginText.Contains('@@PLUGIN_BADGE@@')) { throw 'Web plugin badge does not match RC2.' }
    if ((Digest (EntryBytes ($zip.GetEntry('payload/U30ProVPN.apk')))) -cne $report.controlApkSHA256) { throw 'Control APK digest mismatch.' }
    $moduleProps=[Text.Encoding]::UTF8.GetString((EntryBytes ($zip.GetEntry('module.prop')))) -split '\r?\n'
    if ((@($moduleProps -cmatch '^version=') -join ',') -cne ('version='+$version) -or
        (@($moduleProps -cmatch '^versionCode=') -join ',') -cne 'versionCode=220002') { throw 'Magisk module version mismatch.' }
    $supervisor=[Text.Encoding]::UTF8.GetString((EntryBytes ($zip.GetEntry('payload/vpn-service.sh'))))
    $template=[IO.File]::ReadAllText((Join-Path $PSScriptRoot '../gateway/reference/vpn-service.sh.in')).Replace([string][char]13,'')
    $expectedSupervisor=$template.Replace('@@MIHOMO_SHA256@@',$report.core.sha256)
    foreach ($mode in 'rule','global') {
        $name="config-$mode.yaml"
        $digest=Digest (EntryBytes ($zip.GetEntry("payload/$name")))
        if ($digest -cne $report.configSHA256.$name) { throw "Configuration digest mismatch: $name" }
        $expectedSupervisor=$expectedSupervisor.Replace('@@CONFIG_'+$mode.ToUpperInvariant()+'_SHA256@@',$digest)
    }
    if ($supervisor -match '@@[A-Z0-9_]+@@' -or $supervisor -cne $expectedSupervisor) { throw 'Supervisor does not match pinned template.' }
    $rules=Get-Content -LiteralPath (Join-Path $PSScriptRoot 'rules.json') -Raw | ConvertFrom-Json -AsHashtable
    foreach ($name in 'cn-domain.mrs','cn-ip.mrs','private-domain.mrs') {
        $digest=Digest (EntryBytes ($zip.GetEntry("payload/rules/$name")))
        if ($digest -cne $rules[$name] -or $digest -cne $report.ruleSHA256.$name) { throw "Rule digest mismatch: $name" }
    }
    Write-Output ('RELEASE_ASSETS_VERIFIED: ' + $manifest.files.Count + ' payload entries, all checksums/modes, arm64 ELF, embedded ZIP identity and licenses.')
} finally { $zip.Dispose(); $apk.Dispose() }
