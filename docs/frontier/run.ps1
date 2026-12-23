# PowerShell 7 on Windows. Run from the module root. No tracked files are rewritten.
param(
    [string]$OutputDirectory = (Join-Path ([IO.Path]::GetTempPath()) ("frontier-" + [guid]::NewGuid())),
    [ValidateRange(1, 101)][int]$Rounds = 11,
    [ValidateRange(10, 10000)][int]$Milliseconds = 70,
    [long]$AffinityMask = 4
)
$ErrorActionPreference = 'Stop'
$out = (New-Item -ItemType Directory -Path $OutputDirectory).FullName
$source = (Resolve-Path 'internal/bytealg/index.go').Path
$original = [IO.File]::ReadAllText($source)
$defaultID = 'P32-B4-T63'
$configs = @('Std')
$executables = @{}
Write-Output "Results and test binaries in $out"

foreach ($pair in 32, 64, 128, 256) {
    foreach ($budget in 1, 2, 4, 8) {
        foreach ($cut in 15, 31, 63, 127) {
            $id = "P$pair-B$budget-T$cut"
            $dir = (New-Item -ItemType Directory -Path (Join-Path $out $id)).FullName
            $build = @('test', '-tags=frontier', '-c', '-o', "$dir/")
            if ($id -ne $defaultID) {
                # Use build overlays, keeping all three hot-path decisions constant.
                $code = $original
                $edits = [ordered]@{
                    'hasAVX2 && end-pos >= 32' = "hasAVX2 && end-pos >= $pair"
                    'fails > 4 && fails-4 >' = "fails > $budget && fails-$budget >"
                    'len(needle) <= 63' = "len(needle) <= $cut"
                }
                foreach ($key in $edits.Keys) {
                    if ([regex]::Matches($code,[regex]::Escape($key)).Count -ne 1) { throw "Source changed at $key" }
                    $code = $code.Replace($key, $edits[$key])
                }
                $variant = Join-Path $dir 'index.go'
                $overlay = Join-Path $dir 'overlay.json'
                [IO.File]::WriteAllText($variant,$code)
                $json = @{Replace = @{$source = $variant}} | ConvertTo-Json
                [IO.File]::WriteAllText($overlay,$json)
                $build += "-overlay=$overlay"
            }
            & go @build ./strings ./internal/bytealg
            if ($LASTEXITCODE) { throw "Build failed for $id" }
            foreach ($pkg in 'bytealg','strings') {
                $exe = Join-Path $dir "$pkg.test.exe"
                $checks = & $exe '-test.count=1'
                if ($LASTEXITCODE -or $checks -notcontains 'PASS') { $checks; throw "Tests failed for $id/$pkg" }
            }
            $configs += $id
            $executables[$id] = Join-Path $dir 'strings.test.exe'
        }
        Write-Output "Built and tested $($configs.Count-1) / 64"
    }
}

$executables['Std'] = $executables[$defaultID]
function Measure-IndexConfigurations([string[]]$IDs, [int]$Duration, [string]$File) {
    $rand = [Random]::new(365)
    $log = Join-Path $out $File
    'round,slot,config,first,short_batches,short_ns_batch,long_batches,long_ns_batch' | Set-Content -LiteralPath $log -Encoding ascii
    for ($round=1; $round -le $Rounds; $round++) {
        $order = $IDs.Clone()
        for ($i=$order.Count-1; $i -gt 0; $i--) {
            $j = $rand.Next($i+1)
            $order[$i],$order[$j] = $order[$j],$order[$i]
        }
        foreach ($slot in 0..($order.Count-1)) {
            $id = $order[$slot]
            $impl = if ($id -eq 'Std') { 'Std' } else { 'Fast' }
            $reverse = ($round % 2 -eq 0).ToString().ToLowerInvariant()
            $test = & $executables[$id] '-test.run=^$' "-test.bench=^BenchmarkFrontier$/^$impl$" '-test.benchmem' '-test.cpu=1' "-test.benchtime=$($Duration)ms" "-reverse=$reverse"
            if ($LASTEXITCODE -or $test -notcontains 'PASS') { $test; throw "Benchmark failed for $id" }
            $rows = @($test -match '^Benchmark')
            if ($rows.Count -ne 2) { $test; throw "Expected two rows for $id" }
            $values = [ordered]@{}
            foreach ($line in $rows) {
                if ($line -notmatch '^BenchmarkFrontier/(Fast|Std)/(Short|Long)\s+(\d+)\s+([\d.]+) ns/op\s+0 B/op\s+0 allocs/op\s*$' -or $Matches[1] -ne $impl) {
                    throw "Unexpected format or allocation in $line"
                }
                $values[$Matches[2]] = "$($Matches[3]),$($Matches[4])"
            }
            if ($values.Count -ne 2) { throw 'Missing a metric' }
            "$round,$($slot+1),$id,$(@($values.Keys)[0]),$($values.Short),$($values.Long)" | Add-Content -LiteralPath $log -Encoding ascii
        }
        Write-Output "$File round $round / $Rounds"
    }
}

$proc = [System.Diagnostics.Process]::GetCurrentProcess()
$originalMask = $proc.ProcessorAffinity
try {
    if ($AffinityMask -ne 0) { $proc.ProcessorAffinity = [intptr]$AffinityMask }
    Measure-IndexConfigurations $configs $Milliseconds 'rounds.csv'
    # Fixed follow-up set from the published experiment, never pooled into the curve.
    Measure-IndexConfigurations @('Std',$defaultID,'P64-B1-T63','P64-B2-T63') 300 'confirm.csv'
} finally {
    $proc.ProcessorAffinity = $originalMask
}
go run ./docs/frontier/plot.go $out
if ($LASTEXITCODE) { throw 'Failed to render frontier' }
