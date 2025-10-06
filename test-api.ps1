# test-api-verbose.ps1
# Gamegos Backend API Test Script with verbose, explanatory comments
$baseUrl = "http://127.0.0.1:8001"

function Echo { param($msg) Write-Host "[INFO] $msg" }
function Get-Api { param($endpoint)
Echo "GET istegi: $endpoint (bu endpointten ilgili veriyi cekiyorum)"
try { return Invoke-RestMethod -Uri "$baseUrl/$endpoint" -Method Get }
catch { Echo "Hata: GET $endpoint basarisiz - $_"; return $null }
}
function Post-Api { param($endpoint, $body)
Echo "POST istegi: $endpoint - Body: $(ConvertTo-Json $body) (bu endpoint uzerinden enrollment yapmaya calisiyorum)"
try { return Invoke-RestMethod -Uri "$baseUrl/$endpoint" -Method Post -Body ($body | ConvertTo-Json) -ContentType "application/json" }
catch { Echo "Hata: POST $endpoint basarisiz - $_"; return $null }
}

# --- Players ---
Echo "=== Players Endpoint (Tum oyunculari listeleme) ==="
$players = Get-Api "player"
if ($players) { foreach ($p in $players) { Echo "Player: $($p.username), Level: $($p.level)" } }

# --- Single Player ---
Echo "`n=== Player Detail Endpoint (Bireysel oyuncu) ==="
$firstPlayerId = $players[0].Id
$singlePlayer = Get-Api "player/$firstPlayerId"
if ($singlePlayer) { Echo "Bireysel Player: $($singlePlayer.username), Level: $($singlePlayer.level)" }

# --- Events ---
Echo "`n=== Events Endpoint (Tum etkinlikleri listeleme) ==="
$events = Get-Api "event"
if ($events) { foreach ($e in $events) { Echo "Event: $($e.name), Status: $($e.status)" } }

# --- Enrollment ---
Echo "`n=== Enrollment Endpoint (Player'i bir etkinlige kaydediyorum) ==="
$enrollBody = @{ playerId = 18; eventId = 1 }
$enrollResponse = Post-Api "enrollment/join" $enrollBody
if ($enrollResponse) { Echo "Enrollment Sonucu: $($enrollResponse.message)" }

# --- Groups ---
Echo "`n=== Groups Endpoint (Gruplari listeleme) ==="
$groups = Get-Api "group"
if ($groups) { foreach ($g in $groups) { Echo "Group: $($g.Id), Category: $($g.category), Capacity Left: $($g.capacity_left)" } }

# --- Duplicate Request Test ---
Echo "`n=== Duplicate Enrollment Test (Ayni player tekrar enroll oluyor) ==="
$duplicateResponse = Post-Api "enrollment/join" $enrollBody
if ($duplicateResponse) { Echo "Duplicate Test Response: $($duplicateResponse.message)" }

# --- Concurrent Joins Test ---
Echo "`n=== Concurrent Enrollment Test (Birden fazla player ayni anda join) ==="
$playerIds = $players | Where-Object { $_.Id -ne $null } | Select-Object -First 2 | ForEach-Object { $_.Id }

$jobs = @()
foreach ($playerId in $playerIds) {
    $body = @{ playerId = $playerId; eventId = 1 }
    $jobs += Start-Job -ScriptBlock { param($b,$u) Invoke-RestMethod -Uri "$u/enrollment/join" -Method Post -Body ($b | ConvertTo-Json) -ContentType "application/json" } -ArgumentList $body, $baseUrl
}

# Tum joblar bitene kadar bekle
$jobs | ForEach-Object {
    if ($_ -ne $null) {
        Wait-Job -Job $_ -Timeout 30   # 30 saniye bekle
    }
}

# Sonucları al ve jobları temizle
$jobs | ForEach-Object {
    if ($_ -ne $null) {
        try {
            $res = Receive-Job -Job $_ -ErrorAction Stop
            Echo "Concurrent Response: $($res.message)"
        } catch {
            Echo "Error receiving job: $($_.Exception.Message)"
        } finally {
            # Job bitmemişse zorla durdur
            if ((Get-Job -Id $_.Id).State -ne 'Completed') {
                Stop-Job -Job $_ -Force
            }
            Remove-Job -Job $_ -Force
        }
    }
}




# --- Groups After Enrollment ---
Echo "`n=== Groups After Enrollment (Enrollment sonrasi grup durumunu kontrol) ==="
$groupsAfter = Get-Api "group"
if ($groupsAfter) { foreach ($g in $groupsAfter) { Echo "Group: $($g.Id), Capacity Left: $($g.capacity_left)" } }

Echo "`n=== API Test Complete ==="
