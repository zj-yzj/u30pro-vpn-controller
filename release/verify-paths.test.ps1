$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot 'verify-paths.ps1')
foreach ($bad in @('../oops','payload/../oops','payload\oops','\..\oops','/absolute','a//b','./x','x/')) {
    $rejected=$false
    try { Assert-SafeRelativePath $bad } catch { $rejected=$true }
    if (!$rejected) { throw "Unsafe path accepted: $bad" }
}
Assert-SafeRelativePath 'payload/webctl'
Assert-ManifestInventory @('payload/webctl','module.prop','manifest.json') @('module.prop','payload/webctl')
foreach ($records in @(@('module.prop','module.prop'),@('module.prop','unlisted'))) {
    $rejected=$false
    try { Assert-ManifestInventory @('module.prop','payload/webctl','manifest.json') $records } catch { $rejected=$true }
    if (!$rejected) { throw 'Invalid manifest inventory accepted.' }
}
Write-Output 'VERIFY_PATH_TESTS_OK: traversal, duplicate and unlisted records refused.'
$hash='a'*64
$certLine="Signer #1 certificate SHA-256 digest: $hash"
if ((Get-SigningCertificateDigest @('Signer #1 certificate DN: test', $certLine)) -cne $hash) {
    throw 'Certificate fingerprint was not isolated from the public subject.'
}
foreach ($lines in @(@(), @("Signer #1 certificate SHA-256 digest: short"), @($certLine,$certLine))) {
    $rejected=$false
    try { $null=Get-SigningCertificateDigest $lines } catch { $rejected=$true }
    if (!$rejected) { throw 'Invalid or duplicate signer accepted.' }
}
Write-Output 'VERIFY_CERTIFICATE_TESTS_OK: one signer required.'
$null=Read-ChecksumInventory @("$hash  a.apk","$hash  b.zip") @('a.apk','b.zip')
foreach ($lines in @(@(),@("$hash  a.apk"),@("$hash  a.apk","$hash  a.apk"),@("$hash  a.apk","$hash  b.zip","$hash  extra.txt"))) {
    $rejected=$false
    try { $null=Read-ChecksumInventory $lines @('a.apk','b.zip') } catch { $rejected=$true }
    if (!$rejected) { throw 'Incomplete or duplicated checksum inventory accepted.' }
}
Write-Output 'VERIFY_CHECKSUM_TESTS_OK: empty, truncated, duplicate and extra checksum records refused.'
