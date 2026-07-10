Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

Set-Location $PSScriptRoot

$ts = Get-Date -Format 'yyyyMMddHHmmss'
$citA = "qa_citA_$ts"
$citB = "qa_citB_$ts"
$off = "qa_off_$ts"
$pass = 'Pass123!'

function Invoke-Api {
    param(
        [string]$Method,
        [string]$Url,
        [hashtable]$Headers,
        [object]$BodyObj
    )

    try {
        $params = @{
            Method      = $Method
            Uri         = $Url
            Headers     = $Headers
            ErrorAction = 'Stop'
        }

        if ($null -ne $BodyObj) {
            $params.ContentType = 'application/json'
            $params.Body = ($BodyObj | ConvertTo-Json -Depth 8)
        }

        $resp = Invoke-RestMethod @params
        return [PSCustomObject]@{ ok = $true; status = 200; data = $resp; error = '' }
    }
    catch {
        $code = 0
        $errText = ''
        if ($_.Exception.Response) {
            $code = [int]$_.Exception.Response.StatusCode
            $sr = New-Object IO.StreamReader($_.Exception.Response.GetResponseStream())
            $errText = $sr.ReadToEnd()
        }
        return [PSCustomObject]@{ ok = $false; status = $code; data = $null; error = $errText }
    }
}

function Register-And-Login {
    param([string]$Username, [string]$Role)

    $null = Invoke-Api -Method 'POST' -Url 'http://localhost:8001/auth/register' -Headers @{} -BodyObj @{
        email = "$Username@test.rs"
        username = $Username
        password = $pass
        firstName = 'QA'
        lastName = 'User'
        role = $Role
    }

    $login = Invoke-Api -Method 'POST' -Url 'http://localhost:8001/auth/login' -Headers @{} -BodyObj @{
        username = $Username
        password = $pass
    }

    if (-not $login.ok) {
        throw "Login failed for $Username => $($login.error)"
    }

    return $login.data.token.accessToken
}

$results = New-Object System.Collections.Generic.List[object]
function Add-Result {
    param([string]$Scenario, [bool]$Passed, [string]$Detail)
    $results.Add([PSCustomObject]@{ Scenario = $Scenario; Passed = $Passed; Detail = $Detail }) | Out-Null
}

$tokA = Register-And-Login -Username $citA -Role 'CITIZEN'
$tokB = Register-And-Login -Username $citB -Role 'CITIZEN'
$tokO = Register-And-Login -Username $off -Role 'MUP_OFFICER'

$hA = @{ Authorization = "Bearer $tokA" }
$hB = @{ Authorization = "Bearer $tokB" }
$hO = @{ Authorization = "Bearer $tokO" }

# 1) Citizen create request
$r1 = Invoke-Api POST 'http://localhost:8002/api/requests' $hA @{ type='PASSPORT'; reason='qa1'; isUrgent=$false }
Add-Result 'Create request (citizen A)' $r1.ok $r1.error
$req1 = if ($r1.ok) { $r1.data.id } else { '' }

# 2) Citizen cannot approve
$r2 = Invoke-Api PATCH "http://localhost:8002/api/requests/$req1/status" $hA @{ status='APPROVED' }
Add-Result 'Citizen cannot approve own request' ($r2.status -eq 403) $r2.error

# 3) Officer cannot approve before payment+appointment
$r3 = Invoke-Api PATCH "http://localhost:8002/api/requests/$req1/status" $hO @{ status='APPROVED' }
Add-Result 'Officer cannot approve before payment/appointment' ($r3.status -eq 400) $r3.error

# 4) Wrong payment amount blocked
$r4 = Invoke-Api POST 'http://localhost:8002/api/payments' $hA @{ requestId=$req1; amount=4900; reference='BAD' }
Add-Result 'Payment wrong amount rejected' ($r4.status -eq 400) $r4.error

# 5) Correct payment
$r5 = Invoke-Api POST 'http://localhost:8002/api/payments' $hA @{ requestId=$req1; amount=5000; reference='OK' }
Add-Result 'Payment correct amount succeeds' $r5.ok $r5.error

# 6) Payment visible in history
$r6 = Invoke-Api GET 'http://localhost:8002/api/payments' $hA $null
$hasReq1Payment = $false
if ($r6.ok) {
    $hasReq1Payment = @($r6.data | Where-Object { ($_.request_id -eq $req1) -or ($_.requestId -eq $req1) }).Count -gt 0
}
Add-Result 'Citizen sees payment in history' ($r6.ok -and $hasReq1Payment) $r6.error

# 7) Schedule appointment
$dt1 = (Get-Date).AddDays(1).Date.AddHours(10).ToString('yyyy-MM-ddTHH:mm:ssZ')
$r7 = Invoke-Api POST 'http://localhost:8002/api/appointments' $hA @{ requestId=$req1; dateTime=$dt1; policeStation='PU QA' }
Add-Result 'Schedule appointment for paid IN_PROCESS request' $r7.ok $r7.error

# 8) Officer approve now
$r8 = Invoke-Api PATCH "http://localhost:8002/api/requests/$req1/status" $hO @{ status='APPROVED' }
Add-Result 'Officer approves after payment+appointment' $r8.ok $r8.error

# 9) Citizen A downloads certificate
$r9 = Invoke-Api GET "http://localhost:8002/api/requests/$req1/certificate" $hA $null
Add-Result 'Citizen A downloads certificate after approval' $r9.ok $r9.error

# 10) Citizen B blocked from A certificate
$r10 = Invoke-Api GET "http://localhost:8002/api/requests/$req1/certificate" $hB $null
Add-Result 'Citizen B blocked from A certificate' ($r10.status -eq 403) $r10.error

# 11) Citizen cannot reject approved
$r11 = Invoke-Api PATCH "http://localhost:8002/api/requests/$req1/status" $hA @{ status='REJECTED' }
Add-Result 'Citizen cannot reject approved request' ($r11.status -eq 400) $r11.error

# 12) New request and citizen reject own submitted
$r12 = Invoke-Api POST 'http://localhost:8002/api/requests' $hA @{ type='DRIVER_LICENSE'; reason='qa2'; isUrgent=$false }
$req2 = if ($r12.ok) { $r12.data.id } else { '' }
$r13 = Invoke-Api PATCH "http://localhost:8002/api/requests/$req2/status" $hA @{ status='REJECTED' }
Add-Result 'Citizen can reject own SUBMITTED request' $r13.ok $r13.error

# 13) Cannot schedule rejected/unpaid
$dt2 = (Get-Date).AddDays(2).Date.AddHours(11).ToString('yyyy-MM-ddTHH:mm:ssZ')
$r14 = Invoke-Api POST 'http://localhost:8002/api/appointments' $hA @{ requestId=$req2; dateTime=$dt2; policeStation='PU QA' }
Add-Result 'Cannot schedule for rejected/unpaid request' ($r14.status -eq 400) $r14.error

# 14) New request -> pay -> schedule -> reschedule
$r15 = Invoke-Api POST 'http://localhost:8002/api/requests' $hA @{ type='ID_CARD'; reason='qa3'; isUrgent=$false }
$req3 = if ($r15.ok) { $r15.data.id } else { '' }
$null = Invoke-Api POST 'http://localhost:8002/api/payments' $hA @{ requestId=$req3; amount=1200; reference='OK3' }
$dt3 = (Get-Date).AddDays(3).Date.AddHours(9).ToString('yyyy-MM-ddTHH:mm:ssZ')
$r17 = Invoke-Api POST 'http://localhost:8002/api/appointments' $hA @{ requestId=$req3; dateTime=$dt3; policeStation='PU QA' }
$appt3 = if ($r17.ok) { $r17.data.id } else { '' }
$dt3b = (Get-Date).AddDays(4).Date.AddHours(12).ToString('yyyy-MM-ddTHH:mm:ssZ')
$r18 = Invoke-Api PATCH "http://localhost:8002/api/appointments/$appt3/reschedule" $hA @{ dateTime=$dt3b; policeStation='PU QA 2' }
Add-Result 'Citizen reschedules own appointment' $r18.ok $r18.error

# 15) Citizen B cannot cancel A appointment
$r19 = Invoke-Api DELETE "http://localhost:8002/api/appointments/$appt3" $hB $null
Add-Result 'Citizen B cannot cancel A appointment' ($r19.status -eq 403) $r19.error

# 16) Citizen A cancels own appointment
$r20 = Invoke-Api DELETE "http://localhost:8002/api/appointments/$appt3" $hA $null
Add-Result 'Citizen A can cancel own appointment' (($r20.ok) -or ($r20.status -eq 204)) $r20.error

# 17) Certificate blocked for non-approved request
$r21 = Invoke-Api GET "http://localhost:8002/api/requests/$req2/certificate" $hA $null
Add-Result 'Certificate blocked for non-approved request' ($r21.status -eq 400) $r21.error

$failed = @($results | Where-Object { -not $_.Passed })
Write-Host '--- QA SUMMARY ---'
$results | Format-Table -AutoSize
Write-Host "TOTAL: $($results.Count) scenarios; FAILED: $($failed.Count)"
if ($failed.Count -gt 0) {
    Write-Host '--- FAILED DETAILS ---'
    $failed | Format-Table -AutoSize
    exit 2
}

exit 0
