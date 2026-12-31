param([string] $NativeExecutable)
$ErrorActionPreference = 'Stop'
$modulePath = Join-Path $PSScriptRoot 'WindowsSetupDoctor/WindowsSetupDoctor.psd1'
$manifest = Test-ModuleManifest -Path $modulePath
if ($manifest.Version.ToString() -ne '1.0.0') { throw 'Unexpected manifest version.' }
Import-Module $modulePath -Force
$temp = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString('N'))
[void](New-Item -Path $temp -ItemType Directory)
try {
    $saved = Join-Path $temp 'fixture report.json'
    '{"schemaVersion":1,"platform":"windows","workspace":"my folder","findings":[]}' | Set-Content -LiteralPath $saved
    $report = Read-WindowsSetupDoctorReport -LiteralPath $saved
    if ($report.workspace -ne 'my folder' -or $report.findings.Count -ne 0) { throw 'Saved report check failed.' }

    '{"schemaVersion":"1","platform":"windows","workspace":"my folder","findings":[]}' | Set-Content -LiteralPath $saved
    $invalidRejected = $false
    try { $null = Read-WindowsSetupDoctorReport -LiteralPath $saved } catch { $invalidRejected = $true }
    if (-not $invalidRejected) { throw 'String schema version was accepted.' }

    if ($NativeExecutable) {
        $report = Invoke-WindowsSetupDoctor -Workspace $temp -Executable $NativeExecutable -Redact
        if ($report.platform -ne 'windows' -or $report.schemaVersion -ne 1) { throw 'Native run check failed.' }

        $schema = Get-Content -LiteralPath (Join-Path $PSScriptRoot '../../schemas/report-v1.schema.json') -Raw
        '{"engines":{"node":">=22"}}' | Set-Content -LiteralPath (Join-Path $temp 'package.json')
        foreach ($redact in @($false, $true)) {
            $scanArgs = @('scan', '--workspace', $temp, '--format', 'json')
            if ($redact) { $scanArgs += '--redact' }
            $json = (& $NativeExecutable @scanArgs) -join "`n"
            if ($LASTEXITCODE -or -not (Test-Json -Json $json -Schema $schema)) {
                throw 'Scanner output does not match the version 1 schema.'
            }
        }
        $invalid = $json | ConvertFrom-Json
        $invalid.schemaVersion = 2
        if (Test-Json -Json ($invalid | ConvertTo-Json -Depth 10) -Schema $schema -ErrorAction SilentlyContinue) {
            throw 'The version 1 schema accepted an unsupported report version.'
        }
        $originalPath = $env:PATH
        $exe = (Get-Item -LiteralPath $NativeExecutable).FullName
        $project = New-Item -ItemType Directory -Path (Join-Path $temp 'project')
        $current = New-Item -ItemType Directory -Path (Join-Path $temp 'current')
        $install = New-Item -ItemType Directory -Path (Join-Path $temp 'project tools')
        foreach ($dir in @($project, $current, $install)) {
            Copy-Item -LiteralPath $exe -Destination (Join-Path $dir.FullName 'windowssetupdoctor.exe')
        }
        $nested = New-Item -ItemType Directory -Path (Join-Path $project.FullName 'bin')
        Copy-Item -LiteralPath $exe -Destination (Join-Path $nested.FullName 'windowssetupdoctor.exe')
        $link = New-Item -ItemType Junction -Path (Join-Path $temp 'alias') -Target $project.FullName
        $toolsLink = New-Item -ItemType Junction -Path (Join-Path $temp 'tools alias') -Target $install.FullName
        $inside = New-Item -ItemType Junction -Path (Join-Path $project.FullName 'tools') -Target $install.FullName
        Push-Location -LiteralPath $current.FullName
        try {
            foreach ($path in @(
                (Join-Path $temp 'missing'),
                $inside.FullName,
                ".;..\project tools;$($current.FullName);$($project.FullName);$($nested.FullName);$($link.FullName)\bin",
                (';' * 128 + $install.FullName)
            )) {
                $env:PATH = $path
                try {
                    $null = Invoke-WindowsSetupDoctor -Workspace $project.FullName
                    throw 'Unexpected PATH match.'
                } catch {
                    if ($_.Exception.Message -notlike '*scanner was not found*') { throw }
                }
            }
            $env:PATH = "$($project.FullName);$($install.FullName)"
            $auto = Invoke-WindowsSetupDoctor -Workspace $project.FullName -Redact
            if ($auto.workspace -ne '[redacted]') { throw 'Installed scanner did not run.' }
            # A portable install may use a link on PATH. The workspace itself can also be a link.
            $env:PATH = $toolsLink.FullName
            $auto = Invoke-WindowsSetupDoctor -Workspace $project.FullName -Redact
            if ($auto.workspace -ne '[redacted]') { throw 'Scanner behind a junction did not run.' }
            $env:PATH = $project.FullName
            try {
                $null = Invoke-WindowsSetupDoctor -Workspace $link.FullName
                throw 'Scanner in the resolved workspace was selected.'
            } catch {
                if ($_.Exception.Message -notlike '*scanner was not found*') { throw }
            }
            $env:PATH = "$($project.FullName);$($toolsLink.FullName)"
            $null = Invoke-WindowsSetupDoctor -Workspace $link.FullName -Redact
            $env:PATH = $install.FullName
            # The explicit executable must win even if PATH offers a broken installation.
            Set-Content -LiteralPath (Join-Path $install.FullName 'windowssetupdoctor.exe') -Value 'not an executable'
            $null = Invoke-WindowsSetupDoctor -Workspace $project.FullName -Executable $exe
        } finally {
            $env:PATH = $originalPath
            Pop-Location
            Remove-Item -LiteralPath $link.FullName, $toolsLink.FullName, $inside.FullName
        }
        Write-Host 'Native adapter verified on Windows.'
    }
    Write-Host 'PowerShell module metadata, report import and schema rejection passed.'
} finally {
    Remove-Item -LiteralPath $temp -Recurse -Force
}
