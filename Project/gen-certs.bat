@echo off

setlocal
set "PATH=%PATH%;C:\Program Files\Git\mingw64\bin"
cd /d "%~dp0"

if not exist certs mkdir certs
cd certs

if not exist ca.crt (
    openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -noenc -days 3650 -keyout ca.key -out ca.crt -subj "/CN=bookstore-dev-ca" || exit /b 1
)

call :issue customer-service serverAuth || exit /b 1
call :issue employee-service serverAuth || exit /b 1
call :issue api-gateway clientAuth || exit /b 1
exit /b 0

:issue
> %1.ext (
  echo basicConstraints=critical,CA:FALSE
  echo keyUsage=critical,digitalSignature
  echo extendedKeyUsage=%2
  echo subjectAltName=URI:spiffe://bookstore.local/%1,DNS:%1,DNS:localhost,IP:127.0.0.1 
)

openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:P-256 -noenc -keyout %1.key -out %1.csr -subj "/CN=%1" || exit /b 1
openssl x509 -req -in %1.csr -CA ca.crt -CAkey ca.key -CAcreateserial -days 90 -extfile %1.ext -out %1.crt || exit /b 1
del %1.csr %1.ext
exit /b 0