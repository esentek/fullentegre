// Windows Credential Manager ile jeton saklama. ADR-0036 kural 21:
// jeton düz dosyaya veya localStorage'a yazılmaz, OS kasasında tutulur.

#include "tokenvault.h"

#ifdef Q_OS_WIN
#include <windows.h>
#include <wincred.h>
#endif

const QString TokenVault::ACCESS_KEY = QStringLiteral("access_token");
const QString TokenVault::REFRESH_KEY = QStringLiteral("refresh_token");
const QString TokenVault::SERVER_URL_KEY = QStringLiteral("server_url");
const QString TokenVault::TARGET_PREFIX = QStringLiteral("FullEntegre/");

bool TokenVault::saveAccessToken(const QString &token)
{
    return save(ACCESS_KEY, token);
}

bool TokenVault::saveRefreshToken(const QString &token)
{
    return save(REFRESH_KEY, token);
}

QString TokenVault::loadAccessToken()
{
    return load(ACCESS_KEY);
}

QString TokenVault::loadRefreshToken()
{
    return load(REFRESH_KEY);
}

bool TokenVault::saveServerUrl(const QString &url)
{
    return save(SERVER_URL_KEY, url);
}

QString TokenVault::loadServerUrl()
{
    return load(SERVER_URL_KEY);
}

void TokenVault::clearAll()
{
    remove(ACCESS_KEY);
    remove(REFRESH_KEY);
    remove(SERVER_URL_KEY);
}

bool TokenVault::save(const QString &key, const QString &value)
{
#ifdef Q_OS_WIN
    QString target = TARGET_PREFIX + key;
    QByteArray utf8 = value.toUtf8();

    CREDENTIALW cred = {};
    cred.Type = CRED_TYPE_GENERIC;
    cred.TargetName = reinterpret_cast<LPWSTR>(
        const_cast<ushort *>(target.utf16()));
    cred.CredentialBlobSize = static_cast<DWORD>(utf8.size());
    cred.CredentialBlob = reinterpret_cast<LPBYTE>(utf8.data());
    cred.Persist = CRED_PERSIST_LOCAL_MACHINE;

    return CredWriteW(&cred, 0) != 0;
#else
    Q_UNUSED(key);
    Q_UNUSED(value);
    return false;
#endif
}

QString TokenVault::load(const QString &key)
{
#ifdef Q_OS_WIN
    QString target = TARGET_PREFIX + key;
    PCREDENTIALW pCred = nullptr;

    if (!CredReadW(reinterpret_cast<LPCWSTR>(target.utf16()),
                   CRED_TYPE_GENERIC, 0, &pCred))
    {
        return {};
    }

    QString result = QString::fromUtf8(
        reinterpret_cast<const char *>(pCred->CredentialBlob),
        static_cast<int>(pCred->CredentialBlobSize));

    CredFree(pCred);
    return result;
#else
    Q_UNUSED(key);
    return {};
#endif
}

void TokenVault::remove(const QString &key)
{
#ifdef Q_OS_WIN
    QString target = TARGET_PREFIX + key;
    CredDeleteW(reinterpret_cast<LPCWSTR>(target.utf16()),
                CRED_TYPE_GENERIC, 0);
#else
    Q_UNUSED(key);
#endif
}
