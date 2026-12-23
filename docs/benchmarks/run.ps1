# Run from the module root on Windows. Results go to a new directory.
param(
    [string]$OutputDirectory = (Join-Path ([IO.Path]::GetTempPath()) ("faststd-" + [guid]::NewGuid())),
    [long]$AffinityMask = 4,
    [ValidateRange(1, 1000)][int]$Rounds = 12
)

$ErrorActionPreference = 'Stop'
$out = (New-Item -ItemType Directory -Path $OutputDirectory).FullName
$exe = Join-Path $out 'strings.test.exe'
Write-Output "Recording benchmarks in $out"
go test -c -o $exe ./strings
if ($LASTEXITCODE) { throw 'Could not build the benchmark executable' }

function Invoke-IndexMeasurements([string]$Name, [string]$Pattern, [string]$Duration, [int]$Rows) {
    $path = Join-Path $out "$Name.txt"
    for ($round = 0; $round -lt $Rounds; $round++) {
        $reverse = ($round % 2 -eq 1).ToString().ToLowerInvariant()
        $log = & $exe '-test.run=^Test' "-test.bench=$Pattern" '-test.benchmem' '-test.cpu=1' "-test.benchtime=$Duration" '-test.count=1' "-reverse=$reverse"
        if ($LASTEXITCODE -or ($log -match '^Benchmark').Count -ne $Rows) {
            throw "Incomplete $Name round $($round + 1). Check the installed Go source tree."
        }
        $log | Add-Content -LiteralPath $path -Encoding utf8
        Write-Output "$Name round $($round + 1) / $Rounds"
    }
}

$proc = [System.Diagnostics.Process]::GetCurrentProcess()
$old = $proc.ProcessorAffinity
try {
    if ($AffinityMask -ne 0) { $proc.ProcessorAffinity = [intptr]$AffinityMask }
    Invoke-IndexMeasurements 'bench' '^Benchmark(Index|Corpus|Extra)$' '65ms' 106
    Invoke-IndexMeasurements 'confirm' '^Benchmark(Index|Extra)$/^(Short|Long|Early)$/^(URL|First|Byte|EarlyShared|Small|Prefix)$' '300ms' 12
} finally {
    $proc.ProcessorAffinity = $old
}

go run ./docs/benchmarks/report.go $out
if ($LASTEXITCODE) { throw 'Could not generate the report' }
