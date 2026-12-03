cmake_minimum_required(VERSION 3.16)
project(FullEntegre VERSION 0.1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_AUTOMOC ON)
set(CMAKE_AUTORCC ON)
set(CMAKE_AUTOUIC ON)

find_package(Qt6 REQUIRED COMPONENTS Widgets Network)

add_executable(fullentegre
    src/main.cpp
    src/theme.h
    src/apiclient.h
    src/apiclient.cpp
    src/tokenvault.h
    src/tokenvault.cpp
    src/loginwindow.h
    src/loginwindow.cpp
    src/mainwindow.h
    src/mainwindow.cpp
    src/usermanager.h
    src/usermanager.cpp
    src/platformgrid.h
    src/platformgrid.cpp
    src/platformcredentialpage.h
    src/platformcredentialpage.cpp
    src/orderpanel.h
    src/orderpanel.cpp
)

target_link_libraries(fullentegre PRIVATE
    Qt6::Widgets
    Qt6::Network
)

if(MSVC)
    target_compile_options(fullentegre PRIVATE /utf-8)
endif()

if(WIN32)
    target_link_libraries(fullentegre PRIVATE advapi32 crypt32)
endif()
