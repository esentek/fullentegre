# FullEntegre — yerel denetim betiği (ADR-0030)
#
# CI'ın koşturduğu adımların aynısını yerelde koşturur. "Bende çalışıyordu"
# durumunu ortadan kaldırmak için ikisi aynı komutları kullanıyor.
#
# Kullanım:
#     .\scripts\kontrol.ps1
#     .\scripts\kontrol.ps1 -Atla govulncheck,lint
#
# Bir adım başarısız olursa betik sıfırdan farklı bir kodla çıkar.
#
# CI'dan tek fark: CI testleri `-race` ile koşturuyor. Yarış koşulu
# dedektörü Windows'ta bir C derleyicisi istiyor; her makinede kurulu
# olmadığı için yerelde koşmuyor. Yarış koşulu CI'da yakalanıyor.

[CmdletBinding()]
param(
    # Atlanacak adım adları: fmt, vet, lint, test, govulncheck, build
    [string[]]$Atla = @()
)

Set-StrictMode -Version Latest

$backend = (Resolve-Path (Join-Path $PSScriptRoot '..\fullentegre\backend')).Path
# Surumler .github/workflows/ci.yml ile AYNI tutulur (GOLANGCI_LINT_VERSION,
# GOVULNCHECK_VERSION); biri degisince oteki de degisir.
$golangciSurum = 'v2.16.0'
$govulncheckSurum = 'v1.11.0'
$basarisiz = @()

function Write-Baslik {
    param([string]$Ad, [string]$Komut)
    Write-Host ''
    Write-Host "=== $Ad" -ForegroundColor Cyan
    Write-Host "    $Komut" -ForegroundColor DarkGray
}

# Get-AracYolu, aracı PATH'te ya da GOPATH/bin'de arar; yoksa kurar.
function Get-AracYolu {
    param([string]$Ad, [string]$Paket)

    $yerel = Get-Command $Ad -ErrorAction SilentlyContinue
    if ($null -ne $yerel) { return $yerel.Source }

    $gopath = (& go env GOPATH).Trim()
    $yol = Join-Path $gopath "bin\$Ad.exe"
    if (Test-Path $yol) { return $yol }

    Write-Host "    $Ad kurulu degil, kuruluyor" -ForegroundColor Yellow

    # Arac, go.mod'un hedefledigi Go surumuyle ya da daha yenisiyle
    # derlenmek zorunda; aksi halde golangci-lint "targeted Go version"
    # hatasi veriyor. Surum go.mod'dan okunuyor.
    $goSurum = (Select-String -Path (Join-Path $backend 'go.mod') -Pattern '^go (\d+\.\d+(\.\d+)?)').Matches[0].Groups[1].Value
    $eski = $env:GOTOOLCHAIN
    $env:GOTOOLCHAIN = "go$goSurum"
    try {
        & go install $Paket
    } finally {
        $env:GOTOOLCHAIN = $eski
    }
    if ($LASTEXITCODE -ne 0) { throw "$Ad kurulamadi" }
    if (-not (Test-Path $yol)) { throw "$Ad kuruldu ama $yol bulunamadi" }
    return $yol
}

# Invoke-Adim, bir adımı koşturur ve başarısızlığı kaydeder.
# Verilen blok başarısızlıkta throw etmelidir.
function Invoke-Adim {
    param([string]$Ad, [scriptblock]$Is)

    if ($Atla -contains $Ad) {
        Write-Host ''
        Write-Host "=== $Ad (atlandi)" -ForegroundColor DarkYellow
        return
    }

    try {
        & $Is
        Write-Host '    tamam' -ForegroundColor Green
    } catch {
        $script:basarisiz += $Ad
        Write-Host "    BASARISIZ: $_" -ForegroundColor Red
    }
}

# Invoke-Komut, harici bir komutu koşturur ve çıkış kodu sıfır değilse throw eder.
function Invoke-Komut {
    param([string]$Dosya, [string[]]$Argumanlar)

    & $Dosya @Argumanlar
    if ($LASTEXITCODE -ne 0) {
        throw "$Dosya $($Argumanlar -join ' ') cikis kodu $LASTEXITCODE"
    }
}

Write-Host "FullEntegre denetim" -ForegroundColor White
Write-Host "    $backend" -ForegroundColor DarkGray

Push-Location $backend

Invoke-Adim 'fmt' {
    Write-Baslik 'gofmt' 'gofmt -l .'
    $bicimsiz = & gofmt -l .
    if ($bicimsiz) {
        $bicimsiz | ForEach-Object { Write-Host "      $_" -ForegroundColor Red }
        throw "bicimi bozuk dosya var; 'gofmt -w .' ile duzeltilir"
    }
}

Invoke-Adim 'vet' {
    Write-Baslik 'go vet' 'go vet ./...'
    Invoke-Komut 'go' @('vet', './...')
}

Invoke-Adim 'lint' {
    Write-Baslik 'golangci-lint' 'golangci-lint run ./...'
    $lint = Get-AracYolu 'golangci-lint' "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$golangciSurum"
    Invoke-Komut $lint @('run', './...')
}

Invoke-Adim 'test' {
    # -p 1: paketler sirayla kosar. Bes paket testcontainers ile kendi
    # PostgreSQL konteynerini kaldiriyor; paralel kosumda hepsi ayni anda
    # ayaga kalkmaya calisip Docker'i tikiyor ve testler rastgele dusuyor.
    Write-Baslik 'go test' 'go test -p 1 -timeout 25m ./...'
    Invoke-Komut 'go' @('test', '-p', '1', '-timeout', '25m', './...')
}

Invoke-Adim 'govulncheck' {
    Write-Baslik 'govulncheck' 'govulncheck ./...'
    $vuln = Get-AracYolu 'govulncheck' "golang.org/x/vuln/cmd/govulncheck@$govulncheckSurum"
    Invoke-Komut $vuln @('./...')
}

Invoke-Adim 'build' {
    Write-Baslik 'go build' 'go build ./...'
    Invoke-Komut 'go' @('build', './...')
}

Pop-Location

Write-Host ''
if ($basarisiz.Count -gt 0) {
    Write-Host "DENETIM BASARISIZ — $($basarisiz -join ', ')" -ForegroundColor Red
    exit 1
}

Write-Host 'DENETIM TEMIZ' -ForegroundColor Green
exit 0
