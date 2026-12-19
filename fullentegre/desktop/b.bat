@echo off
rem NINJA, NMAKE DEGIL: nmake dosyalari sirayla derliyor ve dort
rem cekirdegin ucu bos bekliyordu. Tam derleme 326 sn -> 100 sn.
rem
rem Ninja Visual Studio BuildTools ile birlikte geliyor; ayrica bir sey
rem kurulmadi. PATH'te olmadigi icin tam yoluyla cagriliyor.
rem
rem TUZAK: PATH'i bu satirda genisletmek CALISMIYOR. cmd butun komutu
rem bastan ayristirdigi icin %PATH% vcvars64 kosmadan ONCE genisliyor
rem ve cl.exe kayboluyor.
call "C:\Program Files (x86)\Microsoft Visual Studio\2022\BuildTools\VC\Auxiliary\Build\vcvars64.bat" >nul 2>&1
rem Yol betigin kendi klasorunden (%~dp0) turetiliyor; depo nereye
rem kopyalanirsa kopyalansin calisir.
cd /d "%~dp0build"
"C:\Program Files (x86)\Microsoft Visual Studio\2022\BuildTools\Common7\IDE\CommonExtensions\Microsoft\CMake\Ninja\ninja.exe" %*
echo NINJA_EXIT=%ERRORLEVEL%
