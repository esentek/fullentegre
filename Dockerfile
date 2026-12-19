# FullEntegre arka uç — çok aşamalı derleme (ADR-0030)
#
# Go kodlarını kendi bilgisayarımızda yazıyoruz. Yazdıktan sonra yine
# kendi bilgisayarımızda scripts/kontrol.ps1 ile çalıştırıp test
# ediyoruz. Buraya kadar her şey kendi makinemizde oluyor.
#
# Ama bu program bir gün başka bir makinede de çalışacak — bir sunucuda,
# bir müşterinin bilgisayarında. Sorun şu: her makinenin işletim
# sistemi, klasör yapısı, kurulu araçları farklı. Kendi bilgisayarında
# çalışan program başka yerde çalışmayabilir. Bu sorunu çözen araç
# Docker.
#
# Docker, programı "konteyner" denen kapalı bir kutunun içine koyuyor.
# Bu kutunun kendi Linux'u, kendi klasörleri ve kendi ayarları var.
# Program nerede çalışırsa çalışsın hep aynı kutunun içinde olduğu
# için "bende çalışıyordu ama sunucuda çalışmadı" sorunu olmuyor.
#
# Peki bu kutuyu nasıl hazırlıyoruz? İşte bu Dockerfile dosyası o
# kutunun tarifnamesi. Docker bu dosyayı okuyup adım adım kutuyu
# inşa ediyor. Aşağıda iki aşama var:
#
# Birinci aşamada Docker, Go derleyicisi kurulu büyük bir kutu açıyor,
# kodlarımızı oraya kopyalıyor ve derliyor. Derleme sonucunda tek bir
# çalıştırılabilir dosya (binary) oluşuyor. Ama derleyicinin kendisi
# yaklaşık 500 MB yer kaplıyor, ürettiği binary ise sadece 15 MB
# civarında — artık derleyiciye ihtiyacımız yok.
#
# İkinci aşamada bu binary'yi çok daha küçük ve temiz bir kutuya
# taşıyoruz. İkinci kutu sadece binary'yi ve config.yaml'ı taşıyor,
# derleyici yok. Bu iki aşamalı yapıya "multi-stage build" deniyor
# ve sonuç 33 MB'lık küçük bir imaj.
#
# Aşağıda büyük harfle yazılan kelimeler (FROM, WORKDIR, COPY, RUN,
# ENV, USER, EXPOSE, HEALTHCHECK, ENTRYPOINT) Docker'ın kendi
# komutlarıdır. Sadece Dockerfile içinde geçerli, Go ile ilgisi yok.

# ——————————————————————————————————————————
# 1. AŞAMA — DERLEME
# fullentegre/backend klasörü buraya kopyalanır, derlenir, binary üretilir.
# ——————————————————————————————————————————

# FROM: hangi temel imajdan başla.
# golang:1.26-alpine = Go derleyicisi kurulu hafif Linux.
# AS derleme = bu aşamaya "derleme" adını veriyoruz, sonra buradan
# binary'yi alıp 2. aşamaya kopyalayacağız.
#
# İMAJ ÖZETİYLE (digest) SABİT. Etiket (1.26-alpine) yayıncı tarafından
# başka bir imaja kaydırılabiliyor; özet ise imajın içeriğinin parmak izi
# ve değişemiyor. Güncellemek için: docker pull golang:1.26-alpine, sonra
# docker inspect --format '{{index .RepoDigests 0}}' golang:1.26-alpine
# golang:1.26-alpine
FROM golang@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS derleme

# WORKDIR: konteyner içinde çalışma klasörünü belirle.
# Klasör yoksa oluşturur. Bundan sonraki komutlar bu klasörde çalışır.
WORKDIR /derleme

# COPY: bilgisayarımızdan konteyner içine dosya kopyala.
# Önce sadece go.mod ve go.sum kopyalanıyor — kütüphane listesi.
# RUN go mod download: o kütüphaneleri indir.
# Neden ayrı: kaynak kod değişince kütüphaneler yeniden indirilmesin,
# önbellekten gelsin — derleme hızlanır.
COPY fullentegre/backend/go.mod fullentegre/backend/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

# Şimdi bütün kaynak kodu kopyala.
COPY fullentegre/backend/ ./

# RUN go build: Go kodunu derle, tek bir çalıştırılabilir dosya (binary) üret.
# Çıktı: /derleme/server adında bir dosya.
# CGO_ENABLED=0: başka kütüphaneye bağımlı olmayan bağımsız binary üret.
# -trimpath: derleyen bilgisayarın dosya yolları binary'ye girmesin.
# -ldflags="-s -w": binary'den gereksiz bilgileri çıkar, boyut küçülsün.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /derleme/server \
    ./cmd/server

# ——————————————————————————————————————————
# 2. AŞAMA — ÇALIŞMA
# Üstteki derleyici burada yok. Sadece binary ve config.yaml kopyalanır.
# ——————————————————————————————————————————

# İkinci FROM = yeni temiz aşama. alpine:3.21 = 5 MB'lık çıplak Linux.
# 1. aşamadaki Go derleyicisi, kaynak kodlar — hiçbiri buraya gelmiyor.
# Bu da özetiyle sabit (yukarıdaki açıklama).
# alpine:3.21
FROM alpine@sha256:bc21487101ae47172509130ee1092cc273a831968d64b617776d1f69c81e42ab

# RUN apk add: konteynere iki paket kur.
# ca-certificates: pazaryeri API'lerine HTTPS ile bağlanmak için
# tzdata: sipariş zamanlarının doğru saat diliminde görünmesi için
RUN apk add --no-cache ca-certificates tzdata

# RUN adduser: "fullentegre" adında sıradan bir kullanıcı oluştur.
# Neden: programı root (yönetici) olarak çalıştırmak güvenlik riski —
# saldırgan root yetkisi kazanır. Sıradan kullanıcıyla çalıştırmak
# zararı sınırlıyor (ADR-0036).
RUN adduser -D -u 10001 fullentegre

# Bu konteyner içinde uygulama adında çalışma klasörü oluştur.
# Binary ve config.yaml buraya konacak.
WORKDIR /uygulama

# COPY --from=derleme: 1. aşamada üretilen binary'yi bu temiz aşamaya kopyala.
# Sadece binary geliyor — derleyici, kaynak kodlar gelmiyor.
COPY --from=derleme /derleme/server /uygulama/server

# config.yaml'ı da bilgisayarımızdan konteynırdaki /uygulama dizinine kopyala.
COPY fullentegre/backend/config.yaml /uygulama/config.yaml

# GÖRSEL KLASÖRÜ ÖNCEDEN AÇILIYOR VE KULLANICIYA VERİLİYOR.
#
# /uygulama kök'e ait ve yazma izni yok; uygulama "fullentegre"
# kullanıcısıyla çalıştığı için data klasörünü kendisi açamıyordu ve
# yüklenen her görsel "görsel diske yazılamadı" hatası veriyordu.
# Klasör burada açılıyor, sahipliği uygulamaya geçiyor.
RUN mkdir -p /uygulama/data/urun-gorselleri \
    && chown -R fullentegre:fullentegre /uygulama/data

# USER: bundan sonra root değil "fullentegre" kullanıcısı olarak çalış.
USER fullentegre

# Üst satırlarda config.yaml'ı konteynırdaki /uygulama dizinine koymuştuk.
# Ama konteynırda çalışacak olan programımız bu dosyanın konteynır içinde
# nerede olduğunu bilmiyor. Bu yüzden config.yaml'ın bulunduğu dizini bir
# değişkene atayıp programımıza veriyoruz.
#
# ENV CONFIG_DIR=/uygulama dediğimizde konteynırda CONFIG_DIR adında bir
# ortam değişkeni tanımlıyoruz ve değerini "/uygulama" yapıyoruz. Yani
# config.yaml dosyasının bulunduğu /uygulama dizinini CONFIG_DIR adlı
# değişkene bağlamış oluyoruz.
#
# main.go'daki configDir() fonksiyonu da konteynırda çalışacak. O fonksiyonun
# içindeki dir değişkeni bir dizin adını tutuyor (dir = directory = dizin).
# Ortam değişkeni okuyan os.Getenv fonksiyonu CONFIG_DIR'ın değerini alıyor
# — "/uygulama" geliyor — ve dir bu dizin adına sahip oluyor. Sonuçta
# program config.yaml'ı o dizinde arıyor.
#
# Kendi bilgisayarımızda bu değişken yok, o yüzden program "." yani
# kendi yanına bakıyor. Aynı kod, farklı ortamda farklı yerden okuyor.
ENV CONFIG_DIR=/uygulama

# EXPOSE: bu konteyner 8080 portunu dinliyor. Bilgilendirme amaçlı.
EXPOSE 8080

# HEALTHCHECK: Docker belirli aralıklarla "yaşıyor musun" diye sorar.
# /health/ready ucuna istek atar, cevap gelmezse konteyneri "sağlıksız"
# işaretler. docker-compose buna bakarak karar veriyor (ADR-0027).
HEALTHCHECK --interval=15s --timeout=3s --start-period=20s --retries=3 \
    CMD wget --quiet --spider http://127.0.0.1:8080/health/ready || exit 1

# ENTRYPOINT: konteyner açıldığında çalışacak komut.
# "docker run" deyince /uygulama/server başlıyor — yani bizim Go programı.
ENTRYPOINT ["/uygulama/server"]
