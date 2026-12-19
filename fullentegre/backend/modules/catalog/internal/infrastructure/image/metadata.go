// ROL:     DRIVEN ADAPTER
//          public_host.go'nun yardımcısı: görsel herkese açık bir adrese
//          yüklenmeden önce dosyaya gömülü bilgileri (EXIF, GPS konumu,
//          XMP, yorum, metin parçaları) atar.
//
//          YENİDEN KODLAMA YOK: görüntü verisine dokunulmuyor, yalnız
//          bilgi taşıyan parçalar dosyadan çıkarılıyor. Kalite kaybı yok.
// KALIP:   -

package image

import (
	"bytes"
	"encoding/binary"
)

// stripMetadata, görselden gömülü bilgileri atar.
//
// NEDEN: telefonla çekilen fotoğraf çekildiği yerin koordinatını, cihaz
// modelini ve tarihini taşıyor. Görsel herkese açık bir adrese gidiyor;
// o bilgiler oraya gitmemeli.
//
// ÇÖZÜLEMEYEN DOSYA OLDUĞU GİBİ DÖNÜYOR: biçim beklenmedikse dosyayı
// bozmak yerine dokunulmuyor. Bozuk bir dosya kanalda sessizce reddedilir.
func stripMetadata(content []byte) []byte {
	switch {
	case bytes.HasPrefix(content, []byte{0xFF, 0xD8}):
		if out, ok := stripJPEG(content); ok {
			return out
		}
	case bytes.HasPrefix(content, pngSignature):
		if out, ok := stripPNG(content); ok {
			return out
		}
	case len(content) >= 12 && bytes.Equal(content[0:4], []byte("RIFF")) &&
		bytes.Equal(content[8:12], []byte("WEBP")):
		if out, ok := stripWebP(content); ok {
			return out
		}
	}
	return content
}

// keepJPEGMarker, başlık bölümünde KORUNAN APPn işaretleri.
//
//	APP0  (E0)  JFIF: piksel yoğunluğu, görüntülemeye gerekli
//	APP2  (E2)  ICC renk profili: atılırsa renkler kayıyor
//	APP14 (EE)  Adobe: CMYK dosyada renk dönüşümünü söylüyor
//
// Geri kalan APPn (APP1 = EXIF/XMP, GPS burada) ve COM (yorum) atılıyor.
func keepJPEGMarker(marker byte) bool {
	switch marker {
	case 0xE0, 0xE2, 0xEE:
		return true
	}
	if marker >= 0xE0 && marker <= 0xEF {
		return false
	}
	return marker != 0xFE
}

// stripJPEG, JPEG başlığındaki bilgi parçalarını atar.
//
// Başlık parçaları SOS (taramanın başı) işaretine kadar sürüyor; SOS ve
// sonrası sıkıştırılmış görüntü verisi, olduğu gibi kopyalanıyor.
func stripJPEG(in []byte) ([]byte, bool) {
	out := make([]byte, 0, len(in))
	out = append(out, 0xFF, 0xD8)
	i := 2
	for i < len(in) {
		if in[i] != 0xFF {
			return nil, false
		}
		// Dolgu baytları (art arda 0xFF) atlanıyor.
		for i < len(in) && in[i] == 0xFF {
			i++
		}
		if i >= len(in) {
			return nil, false
		}
		marker := in[i]
		i++

		switch {
		case marker == 0xD9: // EOI: veri bitti
			out = append(out, 0xFF, marker)
			return out, true
		case marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7):
			// Uzunluğu olmayan işaretler.
			out = append(out, 0xFF, marker)
			continue
		}

		if i+2 > len(in) {
			return nil, false
		}
		length := int(binary.BigEndian.Uint16(in[i : i+2]))
		if length < 2 || i+length > len(in) {
			return nil, false
		}
		segment := in[i : i+length]
		i += length

		if marker == 0xDA { // SOS: kalan her şey görüntü verisi
			out = append(out, 0xFF, marker)
			out = append(out, segment...)
			out = append(out, in[i:]...)
			return out, true
		}
		if keepJPEGMarker(marker) {
			out = append(out, 0xFF, marker)
			out = append(out, segment...)
		}
	}
	return nil, false
}

// pngSignature, PNG dosyasının ilk sekiz baytı.
var pngSignature = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

// dropPNGChunk, atılan PNG parçaları: EXIF, üç metin biçimi ve zaman
// damgası. Hiçbiri görüntüyü çizmek için gerekmiyor.
var dropPNGChunk = map[string]bool{
	"eXIf": true, "tEXt": true, "iTXt": true, "zTXt": true, "tIME": true,
}

// stripPNG, PNG'deki bilgi parçalarını atar. Her parça kendi CRC'siyle
// birlikte taşınıyor; kalan parçalar değişmediği için CRC yeniden
// hesaplanmıyor.
func stripPNG(in []byte) ([]byte, bool) {
	out := make([]byte, 0, len(in))
	out = append(out, pngSignature...)
	i := len(pngSignature)
	for i < len(in) {
		if i+8 > len(in) {
			return nil, false
		}
		length := int(binary.BigEndian.Uint32(in[i : i+4]))
		typ := string(in[i+4 : i+8])
		end := i + 12 + length
		if length < 0 || end > len(in) || end < i {
			return nil, false
		}
		if !dropPNGChunk[typ] {
			out = append(out, in[i:end]...)
		}
		i = end
		if typ == "IEND" {
			return out, true
		}
	}
	return nil, false
}

// stripWebP, WebP'deki EXIF ve XMP parçalarını atar ve VP8X başlığındaki
// ilgili bayrakları indirir.
func stripWebP(in []byte) ([]byte, bool) {
	out := make([]byte, 12, len(in))
	copy(out, in[:12])
	vp8x := -1
	i := 12
	for i < len(in) {
		if i+8 > len(in) {
			return nil, false
		}
		typ := string(in[i : i+4])
		size := int(binary.LittleEndian.Uint32(in[i+4 : i+8]))
		padded := size + size%2
		end := i + 8 + padded
		if size < 0 || end > len(in) || end < i {
			// Son parçanın dolgu baytı eksik olabiliyor.
			if i+8+size == len(in) {
				end = len(in)
			} else {
				return nil, false
			}
		}
		if typ != "EXIF" && typ != "XMP " {
			if typ == "VP8X" {
				vp8x = len(out)
			}
			out = append(out, in[i:end]...)
		}
		i = end
	}
	if vp8x >= 0 && vp8x+8 < len(out) {
		// Bayraklar: 0x08 EXIF var, 0x04 XMP var.
		out[vp8x+8] &^= 0x08 | 0x04
	}
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(out)-8))
	return out, true
}
