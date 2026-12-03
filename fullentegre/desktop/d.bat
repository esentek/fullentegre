@echo off
call "C:\Program Files (x86)\Microsoft Visual Studio\2022\BuildTools\VC\Auxiliary\Build\vcvars64.bat" >nul 2>&1
C:\Qt\6.8.3\msvc2022_64\bin\windeployqt6.exe "c:\Users\omery\Desktop\FullEntegre\fullentegre\desktop\build\fullentegre.exe" --no-translations
