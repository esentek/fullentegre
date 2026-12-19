@echo off
call "C:\Program Files (x86)\Microsoft Visual Studio\2022\BuildTools\VC\Auxiliary\Build\vcvars64.bat" >nul 2>&1
rem Hedef betigin kendi klasorunden (%~dp0) turetiliyor.
set "HEDEF=%~dp0build"
C:\Qt\6.8.3\msvc2022_64\bin\windeployqt6.exe "%HEDEF%\fullentegre.exe" --no-translations
rem EKRAN TESTLERI DE DAGITILIYOR: test ikilisi Qt6Test.dll istiyor ve
rem windeployqt yalnizca kendisine verilen exe'yi tarıyor. Eskiden bu
rem dosya klasorde eski bir kurulumdan kalmisti; klasor sifirdan
rem kuruldugunda test exe'si "DLL bulunamadi" ile aciliyordu.
if exist "%HEDEF%\ekran_testleri.exe" C:\Qt\6.8.3\msvc2022_64\bin\windeployqt6.exe "%HEDEF%\ekran_testleri.exe" --no-translations

rem Turkce ceviri: Qt'nin kendi dugmeleri (OK / Cancel / Yes / No) Turkce
rem gelsin. windeployqt --no-translations hicbirini kopyalamiyor; bize
rem hepsi degil yalnizca qtbase gerekiyor.
rem OFFSCREEN EKLENTISI: ekran testleri penceresiz kosuyor ve Qt
rem platform eklentisini bulamazsa baslangicta cokuyor. windeployqt
rem yalnizca qwindows.dll kopyaliyor; qt.conf eklenti yolunu bu
rem klasore sabitledigi icin Qt artik kurulum klasorune bakmiyor.
copy /Y "C:\Qt\6.8.3\msvc2022_64\plugins\platforms\qoffscreen.dll" "%HEDEF%\platforms\" >nul

if not exist "%HEDEF%\translations" mkdir "%HEDEF%\translations"
copy /Y "C:\Qt\6.8.3\msvc2022_64\translations\qtbase_tr.qm" "%HEDEF%\translations\" >nul
echo DEPLOY_EXIT=%ERRORLEVEL%
