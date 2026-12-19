// Jeton kasası: access ve refresh jetonlarını işletim sistemi kasasında
// saklar (Windows Credential Manager, ADR-0036 kural 21).
// localStorage veya düz dosya KULLANMAZ — güvenli depolama mecburi.

#ifndef TOKENVAULT_H
#define TOKENVAULT_H

#include <QString>

class TokenVault
{
public:
    static bool saveAccessToken(const QString &token);
    static bool saveRefreshToken(const QString &token);
    static QString loadAccessToken();
    static QString loadRefreshToken();

    // Jetonların alındığı sunucu adresi. Jetonlarla birlikte saklanıyor ve
    // silinirken birlikte siliniyor: refresh jetonu yalnız kendi
    // sunucusuna gönderilsin diye.
    static bool saveServerUrl(const QString &url);
    static QString loadServerUrl();
    static void clearAll();

private:
    static bool save(const QString &key, const QString &value);
    static QString load(const QString &key);
    static void remove(const QString &key);

    static const QString ACCESS_KEY;
    static const QString REFRESH_KEY;
    static const QString SERVER_URL_KEY;
    static const QString TARGET_PREFIX;
};

#endif // TOKENVAULT_H
