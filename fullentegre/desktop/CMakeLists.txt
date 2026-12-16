cmake_minimum_required(VERSION 3.16)
project(FullEntegre VERSION 0.1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_AUTOMOC ON)
set(CMAKE_AUTORCC ON)
set(CMAKE_AUTOUIC ON)

# SVG ZORUNLU: pazaryeri amblemleri SVG. QPixmap SVG'yi ancak Qt'nin
# svg görüntü eklentisi yüklüyse açabiliyor; modül bağlanmadığında
# dosya sessizce boş pixmap dönüyor ve ekran harf yer tutucusuna
# düşüyordu.
find_package(Qt6 REQUIRED COMPONENTS Widgets Network Test Svg)

# Kaynaklar ORTAK BİR KÜTÜPHANEDE, uygulamanın içinde değil.
#
# Sebebi test: testin de aynı kodu bağlaması gerekiyor ve main.cpp iki kere
# bağlanamıyor. Uygulama yalnız main.cpp, geri kalanı bu kütüphane.
add_library(fullentegre_cekirdek STATIC
    # NUNITO ÇEKİRDEĞE BAĞLI: hem uygulama hem ekran testleri aynı
    # fontu kullanıyor. Testler main.cpp'yi çalıştırmıyor, font
    # yalnız uygulamaya bağlansaydı ekran görüntüsü başka bir fontla
    # alınırdı ve ölçüler kullanıcının gördüğünü anlatmazdı.
    resources/fonts.qrc
    src/crashlog.h
    src/crashlog.cpp
    src/dialogs.h
    src/dialogs.cpp
    src/formulabuilder.h
    src/formulabuilder.cpp
    src/theme.h
    src/chevron.h
    src/gorselkutusu.h
    src/tikkutusu.h
    src/amblem.h
    src/categorydropdown.h
    src/categorydropdown.cpp
    src/infopopup.h
    src/infopopup.cpp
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
    src/itemrowform.h
    src/itemrowform.cpp
    src/itemcontentbox.h
    src/itemcontentbox.cpp
    src/itemeditform.h
    src/itemeditform.cpp
    src/itempickerdialog.h
    src/itempickerdialog.cpp
    src/componentpickerdialog.h
    src/componentpickerdialog.cpp
    src/itemlistpage.h
    src/itemlistpage.cpp
    src/itemgrouppage.h
    src/itemgrouppage.cpp
    src/productcategorypage.h
    src/productcategorypage.cpp
    src/categorysourcedialog.h
    src/categorysourcedialog.cpp
    src/smartcategorybrowser.h
    src/smartcategorybrowser.cpp
    src/categorymatchsummary.h
    src/categorymatchsummary.cpp
    src/marketplacecategorydialog.h
    src/marketplacecategorydialog.cpp
    src/categorychangebanner.h
    src/categorychangebanner.cpp
    src/categorypickerdialog.h
    src/categorypickerdialog.cpp
    src/productlistpage.h
    src/productlistpage.cpp
    src/producteditform.h
    src/producteditform.cpp
    src/productlistingspanel.h
    src/productlistingspanel.cpp
    src/unlinkedlistingspage.h
    src/unlinkedlistingspage.cpp
    src/transfertemplatepage.h
    src/transfertemplatepage.cpp
    src/pendingpage.h
    src/pendingpage.cpp
    src/itemgroupdetailpage.h
    src/itemgroupdetailpage.cpp
    src/itemmovementpage.h
    src/reportpage.h
    src/reportpage.cpp
    src/itemmovementpage.cpp
    src/movementdetaildialog.h
    src/movementdetaildialog.cpp
    src/productiondetaildialog.h
    src/productiondetaildialog.cpp
    src/representativeusedialog.h
    src/representativeusedialog.cpp
    src/stockdocumentpage.h
    src/stockdocumentpage.cpp
)

target_link_libraries(fullentegre_cekirdek PUBLIC
    Qt6::Widgets
    Qt6::Network
    Qt6::Svg
)
target_include_directories(fullentegre_cekirdek PUBLIC src)

add_executable(fullentegre src/main.cpp)
target_link_libraries(fullentegre PRIVATE fullentegre_cekirdek)
target_link_libraries(fullentegre PRIVATE
    Qt6::Widgets
    Qt6::Network
    Qt6::Svg
)

if(MSVC)
    # /Zi + /DEBUG: cokme gunlugunun yigin izinde DOSYA ve SATIR
    # gorunsun diye hata ayiklama bilgisi uretiliyor. Calisma hizina
    # etkisi yok; yalnizca yanina bir .pdb dosyasi cikiyor.
    target_compile_options(fullentegre_cekirdek PRIVATE /utf-8 /Zi)
    target_compile_options(fullentegre PRIVATE /utf-8 /Zi)
    target_link_options(fullentegre PRIVATE /DEBUG)
endif()

if(WIN32)
    target_link_libraries(fullentegre_cekirdek PUBLIC advapi32 crypt32 dbghelp)
endif()

# ── Ekran testleri ──
#
# Uygulamayı ekransız (offscreen) açıp pencereleri gerçekten kurar ve
# çizilen sonuca bakar. Uca bakan testler ekranın kendi hatalarını
# yakalamıyor: boş düğme yazısı, satır patlaması, kayık kolon hep burada
# görünüyor.
#
# Çalıştırma:  ctest --test-dir build --output-on-failure
enable_testing()

add_executable(ekran_testleri tests/ekran_testleri.cpp)
target_link_libraries(ekran_testleri PRIVATE fullentegre_cekirdek Qt6::Test)
if(MSVC)
    target_compile_options(ekran_testleri PRIVATE /utf-8)
endif()

add_test(NAME ekran COMMAND ekran_testleri)
# Ekran kartı olmayan makinede de koşsun.
set_tests_properties(ekran PROPERTIES
    ENVIRONMENT "QT_QPA_PLATFORM=offscreen")
