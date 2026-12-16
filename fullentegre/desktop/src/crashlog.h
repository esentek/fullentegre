// ROL:     DRIVING ADAPTER
//          Çökme yakalayıcı. İşletim sisteminin yakalanmamış özel durum
//          kancasına bağlanıp yığın izini dosyaya yazar.
//
//          GELİŞTİRME ARACI: uygulamanın davranışına karışmıyor, yalnız
//          çökerken ne olduğunu kaydediyor. Olmadığında elde yalnız Windows
//          olay günlüğündeki "Qt6Core.dll + 0xf0ed7" kalıyor ve o adres
//          hangi satırda olduğumuzu söylemiyor.
// KALIP:   -

#ifndef CRASHLOG_H
#define CRASHLOG_H

// cokmeGunluguKur, çökme yakalayıcıyı kurar.
//
// main()'in EN BAŞINDA çağrılıyor: daha sonra çağrılırsa arada oluşan
// çökme yakalanmadan geçiyor.
void cokmeGunluguKur();

#endif // CRASHLOG_H
