// ROL:     DRIVING ADAPTER
//          Çökme yakalayıcının Windows uygulaması.
// KALIP:   -

#include "crashlog.h"

#ifdef _WIN32

#include <QCoreApplication>
#include <QDateTime>
#include <QDir>
#include <QFile>
#include <QTextStream>

#include <windows.h>
// dbghelp.h windows.h'den SONRA gelmek zorunda; tersi derlenmiyor.
#include <dbghelp.h>

namespace {

// cokmeDosyasi, günlüğün yolu: çalıştırılabilir dosyanın yanında.
QString cokmeDosyasi()
{
    return QDir(QCoreApplication::applicationDirPath()).filePath("cokme.log");
}

// ozelDurumAdi, Windows özel durum kodunu okunur bir ada çevirir.
const char *ozelDurumAdi(DWORD kod)
{
    switch (kod) {
    case EXCEPTION_ACCESS_VIOLATION:    return "ERISIM IHLALI (gecersiz isaretci)";
    case EXCEPTION_STACK_OVERFLOW:      return "YIGIN TASMASI (sonsuz ozyineleme)";
    case EXCEPTION_INT_DIVIDE_BY_ZERO:  return "SIFIRA BOLME";
    case EXCEPTION_ILLEGAL_INSTRUCTION: return "GECERSIZ KOMUT";
    case EXCEPTION_PRIV_INSTRUCTION:    return "AYRICALIKLI KOMUT";
    default:                            return "BILINMEYEN";
    }
}

// yiginiYaz, hata anındaki çağrı yığınını dosyaya döker.
//
// StackWalk64 kullanılıyor, CaptureStackBackTrace değil: ikincisi bu
// fonksiyonun yığınını verir, bizim istediğimiz HATA ANININ yığını ve o
// yalnız özel durum bağlamından (CONTEXT) yürünebiliyor.
void yiginiYaz(QTextStream &out, CONTEXT *baglam)
{
    HANDLE surec = GetCurrentProcess();
    HANDLE izlek = GetCurrentThread();

    SymSetOptions(SYMOPT_LOAD_LINES | SYMOPT_UNDNAME | SYMOPT_DEFERRED_LOADS);
    SymInitialize(surec, nullptr, TRUE);

    STACKFRAME64 kare;
    ZeroMemory(&kare, sizeof(kare));
    kare.AddrPC.Offset    = baglam->Rip;
    kare.AddrPC.Mode      = AddrModeFlat;
    kare.AddrFrame.Offset = baglam->Rbp;
    kare.AddrFrame.Mode   = AddrModeFlat;
    kare.AddrStack.Offset = baglam->Rsp;
    kare.AddrStack.Mode   = AddrModeFlat;

    // Sembol tamponu: SYMBOL_INFO'nun arkasında ad için yer bırakılıyor.
    char tampon[sizeof(SYMBOL_INFO) + MAX_SYM_NAME * sizeof(TCHAR)];
    ZeroMemory(tampon, sizeof(tampon));
    auto *sembol = reinterpret_cast<SYMBOL_INFO *>(tampon);
    sembol->SizeOfStruct = sizeof(SYMBOL_INFO);
    sembol->MaxNameLen   = MAX_SYM_NAME;

    for (int i = 0; i < 64; ++i) {
        if (!StackWalk64(IMAGE_FILE_MACHINE_AMD64, surec, izlek, &kare,
                         baglam, nullptr, SymFunctionTableAccess64,
                         SymGetModuleBase64, nullptr)) {
            break;
        }
        if (kare.AddrPC.Offset == 0) break;

        const DWORD64 adres = kare.AddrPC.Offset;

        // Modül adı: hangi kütüphanede olduğumuz sembol olmasa da belli.
        QString modul = "?";
        IMAGEHLP_MODULE64 mbilgi;
        ZeroMemory(&mbilgi, sizeof(mbilgi));
        mbilgi.SizeOfStruct = sizeof(mbilgi);
        if (SymGetModuleInfo64(surec, adres, &mbilgi)) {
            modul = QString::fromLocal8Bit(mbilgi.ModuleName);
        }

        QString ad = "?";
        DWORD64 kayma = 0;
        if (SymFromAddr(surec, adres, &kayma, sembol)) {
            ad = QString::fromLocal8Bit(sembol->Name);
        }

        QString yer;
        DWORD satirKayma = 0;
        IMAGEHLP_LINE64 satir;
        ZeroMemory(&satir, sizeof(satir));
        satir.SizeOfStruct = sizeof(satir);
        if (SymGetLineFromAddr64(surec, adres, &satirKayma, &satir)) {
            yer = QString("  %1:%2")
                      .arg(QString::fromLocal8Bit(satir.FileName))
                      .arg(satir.LineNumber);
        }

        out << QString("  #%1  %2!%3 +0x%4%5\n")
                   .arg(i, 2)
                   .arg(modul, ad)
                   .arg(kayma, 0, 16)
                   .arg(yer);
    }

    SymCleanup(surec);
}

LONG WINAPI cokmeKancasi(EXCEPTION_POINTERS *bilgi)
{
    QFile f(cokmeDosyasi());
    if (f.open(QIODevice::Append | QIODevice::Text)) {
        QTextStream out(&f);
        const auto *kayit = bilgi->ExceptionRecord;

        out << "\n========================================================\n";
        out << "ZAMAN      : "
            << QDateTime::currentDateTime().toString(Qt::ISODate) << "\n";
        out << "OZEL DURUM : 0x"
            << QString::number(kayit->ExceptionCode, 16).toUpper()
            << "  " << ozelDurumAdi(kayit->ExceptionCode) << "\n";
        out << "ADRES      : 0x"
            << QString::number(reinterpret_cast<quintptr>(
                   kayit->ExceptionAddress), 16) << "\n";

        // Erişim ihlalinde hangi adrese ne yapılmaya çalışıldığı yazılı.
        if (kayit->ExceptionCode == EXCEPTION_ACCESS_VIOLATION
            && kayit->NumberParameters >= 2) {
            const ULONG_PTR tur  = kayit->ExceptionInformation[0];
            const ULONG_PTR hedef = kayit->ExceptionInformation[1];
            out << "ISLEM      : " << (tur == 0 ? "OKUMA" : "YAZMA")
                << "  hedef adres 0x" << QString::number(hedef, 16) << "\n";
        }

        out << "--- cagri yigini ---\n";
        yiginiYaz(out, bilgi->ContextRecord);
        out << "========================================================\n";
        out.flush();
        f.close();
    }
    return EXCEPTION_EXECUTE_HANDLER;
}

} // namespace

void cokmeGunluguKur()
{
    SetUnhandledExceptionFilter(cokmeKancasi);
}

#else

void cokmeGunluguKur() {}

#endif // _WIN32
