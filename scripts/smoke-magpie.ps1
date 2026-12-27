# PowerShell 7. Use a trusted Windows Magpie CLI. Only the fresh copy is run.
# All requests go to its loopback preview endpoint, with synthetic examples.
[CmdletBinding()]
param(
    [Parameter(Mandatory)] [string] $Magpie,
    [string] $Plugin = (Join-Path $PSScriptRoot '..'),
    [string] $TemporaryRoot = ([System.IO.Path]::GetTempPath()),
    [switch] $CheckSwitches
)
$ErrorActionPreference = 'Stop'
$package = (Get-Item -LiteralPath $Plugin).FullName
$manifest = Get-Content -LiteralPath (Join-Path $package 'package.json') -Raw | ConvertFrom-Json
if ($manifest.name -ne 'magpie-privacy-jp') { throw 'Expected magpie-privacy-jp.' }

function Get-PreviewPort {
    $listener = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0)
    try { $listener.Start(); return $listener.LocalEndpoint.Port } finally { $listener.Stop() }
}
function Start-PreviewProcess {
    param(
        [Parameter(Mandatory)] [string[]] $Arguments,
        [Parameter(Mandatory)] [int] $GatewayPort
    )
    $si = [Diagnostics.ProcessStartInfo]::new($copy)
    $si.WorkingDirectory = $box
    $si.UseShellExecute = $false
    $si.CreateNoWindow = $true
    $si.RedirectStandardOutput = $true
    $si.RedirectStandardError = $true
    foreach ($name in @($si.Environment.Keys)) {
        if ($name.StartsWith('MAGPIE_', [StringComparison]::OrdinalIgnoreCase)) { [void] $si.Environment.Remove($name) }
    }
    foreach ($n in 'HOME','USERPROFILE','XDG_CACHE_HOME','XDG_CONFIG_HOME','LOCALAPPDATA','APPDATA') { $si.Environment[$n] = $box }
    $si.Environment['MAGPIE_ADDR'] = "127.0.0.1:$GatewayPort"
    $si.Environment['MAGPIE_WEB_KEY'] = $sessionKey
    $si.Environment['MAGPIE_PLUGIN_MARKET'] = 'off'
    foreach ($arg in $Arguments) { $si.ArgumentList.Add($arg) }
    $proc = [Diagnostics.Process]::Start($si)
    # Drain diagnostics in memory. Magpie may print a sign-in URL so do not log them.
    $null = $proc.StandardOutput.ReadToEndAsync()
    $null = $proc.StandardError.ReadToEndAsync()
    return $proc
}
$examples = [ordered]@{
    my_number = '個人番号：１２３４－５６７８－９０１９'
    phone = '電話：０９０－１２３４－５６７８'
    postal = '郵便番号：〒１２３－４５６７'
    address = '住所：東京都架空区見本町１丁目２番３号'
    name = '氏名：見本　太郎'
    bank = '口座番号：1234567'
    otp = '認証コードは６５４３２１です。'
    residence = '在留カード番号：ＺＺ００００００００ＡＢ'
    license = '運転免許証番号：第1234-5678-9018号'
    pension = '基礎年金番号：1234-567890'
    health = '保険者番号：123456'
    plate = '車両番号：品川 330 さ 12-34'
    corporate = '法人番号：2123400005678'
    invoice = '登録番号：Ｔ－１２３４５６７８９０１２３'
}
$categories = $manifest.magpie.privacyRules.categories
if ($categories.Count -ne $examples.Count) { throw 'Missing preview fixture.' }
function Set-PreviewCategories {
    param(
        [Parameter(Mandatory)] [string] $Selection,
        [Parameter(Mandatory)] [int] $GatewayPort
    )
    $kinds = @{}
    foreach ($cat in $categories) { $kinds[('plugin:magpie-privacy-jp:'+$cat.id)] = ($Selection -eq 'all' -or $Selection -eq $cat.id) }
    $settings = [ordered]@{lang='ja'; port=$GatewayPort; redactModelOff=$true; noAutoUpdate=$true; redactPersonal=$true; redactKinds=$kinds; gatewayMode='on'}
    $json = $settings | ConvertTo-Json -Depth 6
    [IO.File]::WriteAllText((Join-Path $config 'settings.json'), $json)
}
function Invoke-MaskingPreview {
    param(
        [Parameter(Mandatory)] [Net.Http.HttpClient] $Client,
        [Parameter(Mandatory)] [string] $Origin,
        [Parameter(Mandatory)] [string] $SessionKey,
        [Parameter(Mandatory)] [string] $Text
    )
    $body = @{text=$Text} | ConvertTo-Json -Compress
    $content = [Net.Http.StringContent]::new($body, [Text.Encoding]::UTF8, 'application/json')
    try {
        $res = $Client.PostAsync("$Origin/api/masking/preview", $content).GetAwaiter().GetResult()
        $raw = $res.Content.ReadAsStringAsync().GetAwaiter().GetResult()
        if (!$res.IsSuccessStatusCode) {
            $safe = $raw.Replace($SessionKey, '[hidden]')
            throw ('Preview HTTP ' + [int]$res.StatusCode + ' ' + $safe.Substring(0, [Math]::Min(350, $safe.Length)))
        }
        return ($raw | ConvertFrom-Json)
    } finally { $content.Dispose() }
}
function Test-PreviewMode([string]$Mode) {
    $port = Get-PreviewPort
    $gatewayPort = Get-PreviewPort
    while ($gatewayPort -eq $port) { $gatewayPort = Get-PreviewPort }
    $origin = "http://127.0.0.1:$port"
    $timer = [Diagnostics.Stopwatch]::StartNew()
    $phase = 'start'
    Write-Output ('Starting portable Magpie for ' + $Mode)
    Set-PreviewCategories -Selection $Mode -GatewayPort $gatewayPort
    $web = Start-PreviewProcess -GatewayPort $gatewayPort -Arguments @('web','--no-open','--gateway','--addr',"127.0.0.1:$port")
    $handler = [Net.Http.HttpClientHandler]::new()
    $handler.UseProxy = $false
    $handler.AllowAutoRedirect = $false
    $client = [Net.Http.HttpClient]::new($handler)
    $client.Timeout = [TimeSpan]::FromSeconds(60)
    try {
        $ready = $false
        for ($i=0; $i -lt 100; $i++) {
            if ($web.HasExited) { throw ('Test server exited with status ' + $web.ExitCode) }
            try {
                $login = $client.GetAsync($origin+'/?k='+$sessionKey).GetAwaiter().GetResult()
                if ([int]$login.StatusCode -eq 303) { $ready=$true; break }
            } catch [System.Net.Http.HttpRequestException] {}
            Start-Sleep -Milliseconds 100
        }
        if (!$ready) { throw 'The portable preview server did not become ready.' }
        $errors = @()
        foreach ($cat in $categories) {
            $text = $examples[$cat.id]
            if (!$text) { throw 'No synthetic input.' }
            $phase = $cat.id
            $preview = Invoke-MaskingPreview -Client $client -Origin $origin -SessionKey $sessionKey -Text $text
            $found = @($preview.hits | Where-Object { $_.by -eq 'plugin' -and $_.kind -eq $cat.label })
            $expected = $Mode -eq 'all' -or $Mode -eq $cat.id
            $masked = $found.Count -eq 1 -and $preview.text.Contains($found[0].placeholder) -and $preview.text -ne $text
            if ($masked -ne $expected -or (!$expected -and @($preview.hits | Where-Object { $_.kind -like 'JP_*' }).Count -gt 0)) {
                $errors += $cat.id
                Write-Output ('Unexpected result ' + $cat.id + ' ' + ($preview | ConvertTo-Json -Depth 4 -Compress))
            }
        }
        $control = '注文番号：09012345678。主人公の名前：見本太郎。東京都へ旅行する。'
        $phase = 'negative control'
        $preview = Invoke-MaskingPreview -Client $client -Origin $origin -SessionKey $sessionKey -Text $control
        if (@($preview.hits | Where-Object { $_.kind -like 'JP_*' }).Count -gt 0) { $errors += 'control' }
        if ($errors.Count) {throw ('Unexpected plugin results in '+$Mode+' for '+($errors -join ', '))}
        Write-Output ('PASS ' + $Mode + ' | ' + $categories.Count + ' category checks and one negative control | ' + $timer.ElapsedMilliseconds + ' ms')
    } catch [System.Threading.Tasks.TaskCanceledException] {
        throw ('Timeout in mode ' + $Mode + ' at ' + $phase)
    } finally {
        $client.Dispose()
        if (!$web.HasExited) { $web.Kill($true); $web.WaitForExit() }
        $web.Dispose()
    }
}
$boxName = 'mpjp-smoke-' + [guid]::NewGuid().ToString('N')
$box = (New-Item -ItemType Directory -Path (Join-Path $TemporaryRoot $boxName)).FullName
try {
    New-Item -ItemType File -Path (Join-Path $box '.portable') | Out-Null
    $config = (New-Item -ItemType Directory -Path (Join-Path $box 'data')).FullName
    $copy = Join-Path $box 'magpie.exe'
    Copy-Item -LiteralPath $Magpie -Destination $copy
    $sessionKey = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(24))
    $installPort = Get-PreviewPort
    Set-PreviewCategories -Selection 'all' -GatewayPort $installPort
    $install = Start-PreviewProcess -GatewayPort $installPort -Arguments @('plugin','add',$package)
    try {
        if (!$install.WaitForExit(45000)) { throw 'Install timeout.' }
        if ($install.ExitCode -ne 0 -or !(Test-Path (Join-Path $config 'plugins.json'))) {
            throw 'Failed to install into the temporary portable profile.'
        }
    } finally {
        try {
            if (!$install.HasExited) {
                $install.Kill($true)
                $install.WaitForExit()
            }
        } finally { $install.Dispose() }
    }
    Test-PreviewMode 'all'
    if ($CheckSwitches) { Test-PreviewMode 'phone'; Test-PreviewMode 'none' }
} finally {
    # Only this invocation's freshly generated directory can be removed.
    if ((Split-Path -Leaf $box) -eq $boxName) {
        # Windows may briefly retain a file handle after the process exits.
        foreach ($delay in 0, 50, 150, 300) {
            if ($delay) { Start-Sleep -Milliseconds $delay }
            Remove-Item -Recurse -LiteralPath $box -Force -ErrorAction SilentlyContinue
            if (!(Test-Path -LiteralPath $box)) { break }
        }
        if (Test-Path -LiteralPath $box) { Write-Warning "Could not remove temporary profile: $box" }
    }
}
