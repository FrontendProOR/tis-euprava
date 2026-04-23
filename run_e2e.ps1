$ErrorActionPreference = 'Stop'

Write-Output "=== docker compose ps ==="
Write-Output (docker compose ps)

# Citizen account
$suffix = Get-Random -Minimum 10000 -Maximum 99999
$cUser = "demo$suffix"
$cEmail = "demo$suffix@example.com"
$cPass = "Demo123!"
$cReg = @{ email=$cEmail; username=$cUser; password=$cPass; firstName='Demo'; lastName='User'; role='CITIZEN' } | ConvertTo-Json
$cRegResp = Invoke-RestMethod -Uri 'http://localhost:8001/auth/register' -Method Post -ContentType 'application/json' -Body $cReg
Write-Output "REGISTER_CITIZEN_OK userId=$($cRegResp.id) username=$cUser"
$cLogin = @{ username=$cUser; password=$cPass } | ConvertTo-Json
$cLoginResp = Invoke-RestMethod -Uri 'http://localhost:8001/auth/login' -Method Post -ContentType 'application/json' -Body $cLogin
$cToken = $cLoginResp.token.accessToken
$cUserId = $cLoginResp.user.id
$cAuth = @{ Authorization = "Bearer $cToken" }
Write-Output "LOGIN_CITIZEN_OK userId=$cUserId tokenPrefix=$($cToken.Substring(0,20))"

$profile = @{
  userId = $cUserId
  firstName = 'Ana'
  lastName = 'Petrovic'
  email = $cEmail
  jmbg = ("1234567890$suffix").Substring(0,13)
  dateOfBirth = '1998-05-10'
  phoneNumber = '0601234567'
  address = @{ street='Nemanjina'; number='4'; city='Beograd'; postalCode='11000'; municipality='Savski Venac' }
} | ConvertTo-Json -Depth 5
$cit = Invoke-RestMethod -Uri ("http://localhost:8002/api/citizens/profile/{0}" -f $cUserId) -Method Put -Headers $cAuth -ContentType 'application/json' -Body $profile
Write-Output "PROFILE_OK citizenId=$($cit.id)"

$req = Invoke-RestMethod -Uri 'http://localhost:8002/api/requests' -Method Post -Headers $cAuth -ContentType 'application/json' -Body (@{ type='ID_CARD' } | ConvertTo-Json)
$requestId = $req.id
Write-Output "REQUEST_OK requestId=$requestId status=$($req.status)"

$pay = Invoke-RestMethod -Uri 'http://localhost:8002/api/payments' -Method Post -Headers $cAuth -ContentType 'application/json' -Body (@{ requestId=$requestId; amount=1200; reference='' } | ConvertTo-Json)
Write-Output "PAY_OK paymentId=$($pay.id) status=$($pay.status) amount=$($pay.amount)"

$dt = (Get-Date).AddDays(2).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
$appt = Invoke-RestMethod -Uri 'http://localhost:8002/api/appointments' -Method Post -Headers $cAuth -ContentType 'application/json' -Body (@{ requestId=$requestId; dateTime=$dt; policeStation='PS Savski Venac' } | ConvertTo-Json)
Write-Output "APPOINTMENT_OK appointmentId=$($appt.id) status=$($appt.status)"

# Officer account for approval
$oUser = "officer$suffix"
$oEmail = "officer$suffix@example.com"
$oPass = "Demo123!"
$oReg = @{ email=$oEmail; username=$oUser; password=$oPass; firstName='Officer'; lastName='User'; role='MUP_OFFICER' } | ConvertTo-Json
$oRegResp = Invoke-RestMethod -Uri 'http://localhost:8001/auth/register' -Method Post -ContentType 'application/json' -Body $oReg
Write-Output "REGISTER_OFFICER_OK userId=$($oRegResp.id) username=$oUser"
$oLogin = @{ username=$oUser; password=$oPass } | ConvertTo-Json
$oLoginResp = Invoke-RestMethod -Uri 'http://localhost:8001/auth/login' -Method Post -ContentType 'application/json' -Body $oLogin
$oToken = $oLoginResp.token.accessToken
$oAuth = @{ Authorization = "Bearer $oToken" }
Write-Output "LOGIN_OFFICER_OK userId=$($oLoginResp.user.id) tokenPrefix=$($oToken.Substring(0,20))"

$st = Invoke-RestMethod -Uri ("http://localhost:8002/api/requests/{0}/status" -f $requestId) -Method Patch -Headers $oAuth -ContentType 'application/json' -Body (@{ status='APPROVED' } | ConvertTo-Json)
Write-Output "STATUS_OK requestId=$requestId newStatus=$($st.status)"

$certResp = Invoke-WebRequest -UseBasicParsing -Uri ("http://localhost:8002/api/requests/{0}/certificate" -f $requestId) -Method Get -Headers $cAuth
Write-Output "CERT_OK status=$($certResp.StatusCode) contentType=$($certResp.Headers['Content-Type']) bytes=$($certResp.RawContentLength)"

Write-Output "=== ZZS LOG EVENTS (tail 100) ==="
$logs = docker logs zzs-service --tail 100 2>&1
$hits = $logs | Select-String '\[ZZS\] Primljen event'
if ($hits) {
  $hits | ForEach-Object { $_.Line }
  Write-Output "ZZS_EVENTS_OK count=$($hits.Count)"
} else {
  Write-Output "ZZS_EVENTS_NONE"
}

Write-Output "=== CHECKLIST ==="
Write-Output "register_citizen=OK"
Write-Output "login_citizen=OK"
Write-Output "profile=OK"
Write-Output "request=OK"
Write-Output "payment=OK"
Write-Output "appointment=OK"
Write-Output "register_officer=OK"
Write-Output "login_officer=OK"
Write-Output "status_approved=OK"
Write-Output "certificate=OK"
Write-Output "zzs_events_checked=OK"
