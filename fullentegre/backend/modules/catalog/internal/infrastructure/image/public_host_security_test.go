// ROL:     DRIVEN ADAPTER
//          Görsel barındırmanın güvenlik testleri: silinebilir kopya,
//          yalnız kendi host'larımıza istek, gömülü bilgilerin atılması.
//          Hepsi httptest ile YERELDE koşuyor; gerçek host'a gidilmiyor.
// KALIP:   -

package image

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"fullentegre/modules/catalog/internal/domain"
)

// deletableHost, 0x0.st gibi davranan sahte host: yüklemede X-Token
// başlığı veriyor, dosya adresine token + delete ile POST gelirse siliyor.
type deletableHost struct {
	srv  *httptest.Server
	doer *testDoer

	mu       sync.Mutex
	uploads  [][]byte
	deleted  map[string]string // yol → gelen token
	uploadNo int
}

func newDeletableHost(t *testing.T) *deletableHost {
	t.Helper()
	h := &deletableHost{deleted: map[string]string{}}
	mux := http.NewServeMux()
	h.srv = httptest.NewTLSServer(mux)
	t.Cleanup(h.srv.Close)
	h.doer = &testDoer{client: h.srv.Client()}

	mux.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		f, _, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		body, _ := io.ReadAll(f)
		h.mu.Lock()
		h.uploads = append(h.uploads, body)
		h.uploadNo++
		n := h.uploadNo
		h.mu.Unlock()
		w.Header().Set("X-Token", "gizli-anahtar")
		_, _ = w.Write([]byte(h.srv.URL + "/f/" + string(rune('a'+n)) + ".jpg\n"))
	})
	mux.HandleFunc("/f/", func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		defer h.mu.Unlock()
		if r.Method == http.MethodPost {
			_ = r.ParseMultipartForm(1 << 20)
			if _, ok := r.MultipartForm.Value["delete"]; !ok {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			h.deleted[r.URL.Path] = r.FormValue("token")
			return
		}
		if _, gone := h.deleted[r.URL.Path]; gone {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(jpegBytes())
	})
	return h
}

func (h *deletableHost) chain() *PublicHost {
	opt := fakeHost("silinebilir", h.srv.URL+"/upload", longLife)
	opt.tokenHeader = "X-Token"
	return &PublicHost{client: h.doer, hosts: []hostOption{opt}}
}

// CATBOX ZİNCİRDE YOK ve her host ya silinebilir ya da süreli.
func TestZincirdeKaliciSilinemezHostYok(t *testing.T) {
	for _, h := range defaultHosts() {
		if strings.Contains(h.endpoint, "catbox.moe/user") || h.name == "catbox" {
			t.Fatalf("kalıcı ve silinemeyen host zincirde: %s", h.name)
		}
		if h.tokenHeader == "" && h.lifetime > 72*time.Hour {
			t.Errorf("%s ne silinebilir ne de kısa ömürlü (%v)", h.name, h.lifetime)
		}
		if len(h.servedFrom) == 0 {
			t.Errorf("%s için izinli ad yok", h.name)
		}
	}
}

// SİLME ANAHTARI YÜKLEMEDEN ALINIYOR ve silme isteği anahtarla gidiyor.
func TestSilinebilirHostAnahtarVeriyorVeSiliniyor(t *testing.T) {
	h := newDeletableHost(t)
	host := h.chain()

	url, token, err := host.Upload(context.Background(), "a.jpg", jpegBytes())
	if err != nil {
		t.Fatalf("yükleme başarısız: %v", err)
	}
	if token != "gizli-anahtar" {
		t.Fatalf("silme anahtarı alınmadı: %q", token)
	}

	if err := host.Delete(context.Background(), url, token); err != nil {
		t.Fatalf("silme başarısız: %v", err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.deleted) != 1 {
		t.Fatalf("silme isteği gitmedi: %v", h.deleted)
	}
	for _, got := range h.deleted {
		if got != "gizli-anahtar" {
			t.Errorf("silme isteği yanlış anahtarla gitti: %q", got)
		}
	}
}

// YABANCI ADRESE İSTEK ATILMIYOR: doğrulama ve silme yalnız zincirdeki
// host'ların adresine gidiyor (sunucu taraflı istek sahteciliği).
func TestYabanciAdreseIstekAtilmiyor(t *testing.T) {
	h := newDeletableHost(t)
	host := h.chain()

	for _, bad := range []string{
		"https://169.254.169.254/latest/meta-data/x.jpg",
		"http://127.0.0.1/x.jpg", // https değil
		"https://ic-servis.local/x.jpg",
		"https://kullanici@" + strings.TrimPrefix(h.srv.URL, "https://") + "/f/b.jpg",
		"file:///etc/passwd",
	} {
		if err := host.Verify(context.Background(), bad); err == nil {
			t.Errorf("yabancı adres doğrulandı: %s", bad)
		}
		_ = host.Delete(context.Background(), bad, "anahtar")
	}
	if h.doer.calls != 0 {
		t.Fatalf("yabancı adreslere %d istek atıldı; hiç atılmamalıydı", h.doer.calls)
	}
}

// AYAKTAKİ ADRES YENİDEN YÜKLENMİYOR; ölüsü yenileniyor ve eski kopya
// siliniyor.
func TestEnsurePublicAyaktakiAdresiYenidenYuklemiyor(t *testing.T) {
	h := newDeletableHost(t)
	local := NewLocalStore(t.TempDir())
	path, _, err := local.Save(context.Background(), "x.jpg", jpegBytes())
	if err != nil {
		t.Fatalf("yerel kayıt başarısız: %v", err)
	}
	store := NewStore(local, h.chain())

	pub, err := store.Publish(context.Background(), path)
	if err != nil {
		t.Fatalf("yükleme başarısız: %v", err)
	}
	img := domain.ProductImage{
		Position: 1, Source: domain.ImageFromFile, LocalPath: path,
		PublicURL: pub.URL, PublicDeleteToken: pub.DeleteToken,
	}

	// Ayakta: yükleme yok.
	fresh, changed, err := store.EnsurePublic(context.Background(), img)
	if err != nil || changed || fresh.PublicURL != pub.URL {
		t.Fatalf("ayaktaki adres değişti: %v %v %q", err, changed, fresh.PublicURL)
	}
	if len(h.uploads) != 1 {
		t.Fatalf("ayaktaki adres için yeniden yüklendi (%d yükleme)", len(h.uploads))
	}

	// Ölü: kopya host'tan silinmiş gibi davranıyor.
	_ = store.RemovePublic(context.Background(), pub.URL, pub.DeleteToken)
	fresh, changed, err = store.EnsurePublic(context.Background(), img)
	if err != nil || !changed {
		t.Fatalf("ölü adres yenilenmedi: %v %v", err, changed)
	}
	if fresh.PublicURL == pub.URL || fresh.PublicDeleteToken == "" {
		t.Errorf("yeni adres/anahtar gelmedi: %+v", fresh)
	}
	if len(h.uploads) != 2 {
		t.Errorf("%d yükleme, 2 bekleniyordu", len(h.uploads))
	}
}

// ── Gömülü bilgilerin atılması ────────────────────────────────────────────

// jpegWithExif, APP0 + APP1(EXIF, GPS) + COM + DQT + SOS + veri + EOI
// içeren elle kurulmuş bir JPEG.
func jpegWithExif() []byte {
	seg := func(marker byte, payload []byte) []byte {
		out := []byte{0xFF, marker, 0, 0}
		binary.BigEndian.PutUint16(out[2:], uint16(len(payload)+2))
		return append(out, payload...)
	}
	var b bytes.Buffer
	b.Write([]byte{0xFF, 0xD8})
	b.Write(seg(0xE0, []byte("JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00")))
	b.Write(seg(0xE1, append([]byte("Exif\x00\x00GPSLatitude=41.0082;Model=Telefon"),
		make([]byte, 64)...)))
	b.Write(seg(0xFE, []byte("gizli yorum")))
	b.Write(seg(0xDB, make([]byte, 65)))
	b.Write(seg(0xDA, []byte{1, 1, 0, 0, 63, 0}))
	b.Write(bytes.Repeat([]byte{0x12, 0x34}, 200)) // görüntü verisi
	b.Write([]byte{0xFF, 0xD9})
	return b.Bytes()
}

func TestJPEGdenExifAtiliyorGoruntuKoruyor(t *testing.T) {
	in := jpegWithExif()
	out := stripMetadata(in)

	for _, secret := range []string{"Exif", "GPSLatitude", "Telefon", "gizli yorum"} {
		if bytes.Contains(out, []byte(secret)) {
			t.Errorf("%q atılmadı", secret)
		}
	}
	if !bytes.Contains(out, []byte("JFIF")) {
		t.Error("JFIF (APP0) atıldı; korunmalıydı")
	}
	if !bytes.HasSuffix(out, append(bytes.Repeat([]byte{0x12, 0x34}, 200), 0xFF, 0xD9)) {
		t.Error("görüntü verisi değişti")
	}
	if !bytes.HasPrefix(out, []byte{0xFF, 0xD8, 0xFF, 0xE0}) {
		t.Error("JPEG başı bozuldu")
	}
	if len(out) >= len(in) {
		t.Errorf("boyut küçülmedi: %d → %d", len(in), len(out))
	}
}

func TestPNGdenMetinParcalariAtiliyor(t *testing.T) {
	chunk := func(typ string, data []byte) []byte {
		out := make([]byte, 8)
		binary.BigEndian.PutUint32(out, uint32(len(data)))
		copy(out[4:], typ)
		out = append(out, data...)
		crc := crc32.ChecksumIEEE(append([]byte(typ), data...))
		return binary.BigEndian.AppendUint32(out, crc)
	}
	var b bytes.Buffer
	b.Write(pngSignature)
	b.Write(chunk("IHDR", make([]byte, 13)))
	b.Write(chunk("tEXt", []byte("Author\x00Gizli Kisi")))
	b.Write(chunk("eXIf", []byte("MM\x00*GPS")))
	b.Write(chunk("IDAT", bytes.Repeat([]byte{7}, 100)))
	b.Write(chunk("IEND", nil))

	out := stripMetadata(b.Bytes())
	for _, secret := range []string{"tEXt", "Gizli Kisi", "eXIf"} {
		if bytes.Contains(out, []byte(secret)) {
			t.Errorf("%q atılmadı", secret)
		}
	}
	for _, keep := range []string{"IHDR", "IDAT", "IEND"} {
		if !bytes.Contains(out, []byte(keep)) {
			t.Errorf("%q atıldı; korunmalıydı", keep)
		}
	}
}

// HOST'A GİDEN DOSYADA EXIF YOK; yerel kopya olduğu gibi duruyor.
func TestYuklenenDosyadaExifYok(t *testing.T) {
	h := newDeletableHost(t)
	local := NewLocalStore(t.TempDir())
	path, _, err := local.Save(context.Background(), "x.jpg", jpegWithExif())
	if err != nil {
		t.Fatalf("yerel kayıt başarısız: %v", err)
	}
	store := NewStore(local, h.chain())

	if _, err := store.Publish(context.Background(), path); err != nil {
		t.Fatalf("yükleme başarısız: %v", err)
	}
	if len(h.uploads) != 1 || bytes.Contains(h.uploads[0], []byte("GPSLatitude")) {
		t.Fatal("host'a giden dosyada konum bilgisi var")
	}
	kept, _, _ := local.Read(path)
	if !bytes.Contains(kept, []byte("GPSLatitude")) {
		t.Error("yerel asıl kopya değiştirildi")
	}
}

// BOZUK DOSYA OLDUĞU GİBİ DÖNÜYOR: çözülemeyen dosya bozulmuyor.
func TestCozulemeyenDosyayaDokunulmuyor(t *testing.T) {
	in := append([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0xFF, 0xFF}, make([]byte, 10)...)
	if out := stripMetadata(in); !bytes.Equal(out, in) {
		t.Error("çözülemeyen dosya değiştirildi")
	}
}
