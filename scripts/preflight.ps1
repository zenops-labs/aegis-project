# Read-only preflight for a Project Aegis participant machine (Windows).
#
# Prints versions and capacity. Installs nothing, changes nothing, reads no
# credential file. Safe to run on a work laptop.
#
# Usage: powershell -ExecutionPolicy Bypass -File scripts/preflight.ps1

$ErrorActionPreference = 'SilentlyContinue'

function Section($Name) { Write-Host "`n== $Name ==" }

function Probe($Label, $Command, $Arguments) {
    $cmd = Get-Command $Command
    if (-not $cmd) {
        Write-Host ("{0,-14} MISSING" -f $Label)
        return
    }
    $out = & $Command @Arguments 2>&1 | Select-Object -First 1
    Write-Host ("{0,-14} {1}" -f $Label, $out)
}

Section 'os and hardware'
Write-Host ("{0,-14} {1}" -f 'windows', [System.Environment]::OSVersion.VersionString)
Write-Host ("{0,-14} {1}" -f 'arch', $env:PROCESSOR_ARCHITECTURE)
$cpu = Get-CimInstance Win32_Processor | Select-Object -First 1
Write-Host ("{0,-14} {1}" -f 'cpu', $cpu.Name.Trim())
Write-Host ("{0,-14} {1} logical" -f 'cores', $cpu.NumberOfLogicalProcessors)
$ramGb = [math]::Round((Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory / 1GB)
Write-Host ("{0,-14} {1} GB" -f 'memory', $ramGb)
$disk = Get-PSDrive -Name C
Write-Host ("{0,-14} {1} GB free" -f 'disk C:', [math]::Round($disk.Free / 1GB))

Section 'virtualisation and WSL'
$virt = (Get-CimInstance Win32_ComputerSystem).HypervisorPresent
Write-Host ("{0,-14} {1}" -f 'hypervisor', $virt)
Probe 'wsl' 'wsl.exe' @('--status')
Write-Host '  (WSL2 is required for the Docker Desktop Linux backend)'

Section 'container runtime'
Probe 'docker cli' 'docker' @('--version')
$server = & docker info --format '{{.ServerVersion}}' 2>$null
if ($server) {
    $arch = & docker info --format '{{.Architecture}}' 2>$null
    Write-Host ("{0,-14} {1}, {2}" -f 'docker srv', $server, $arch)
} else {
    Write-Host ("{0,-14} {1}" -f 'docker srv', 'not running')
}

Section 'kubernetes'
Probe 'kubectl' 'kubectl' @('version', '--client')
Probe 'k3d' 'k3d' @('version')
Probe 'kind' 'kind' @('version')
Probe 'helm' 'helm' @('version', '--short')

Section 'build and iac'
Probe 'tofu' 'tofu' @('version')
Probe 'rustc' 'rustc' @('--version')
Probe 'cargo' 'cargo' @('--version')
Probe 'go' 'go' @('version')
Probe 'node' 'node' @('--version')
Probe 'python3' 'python' @('--version')

Section 'security and delivery'
Probe 'trivy' 'trivy' @('--version')
Probe 'gitleaks' 'gitleaks' @('version')
Probe 'k6' 'k6' @('version')
Probe 'gh' 'gh' @('--version')
Probe 'aws' 'aws' @('--version')

Write-Host "`nReport this whole output back to the team."
Write-Host 'Never paste credentials, tokens or account IDs into a report.'
