// ROL:     DOMAIN
//          Reçete çizgesinin çevrim kontrolü. Saf Go; grafı dışarıdan
//          alıyor, veritabanı görmüyor (ADR-0005).
// KALIP:   -

package domain

// ComponentGraph, bir satıcının reçete çizgesi: hangi kalem hangi kalemleri
// içeriyor.
//
// Çizge, ağaç DEĞİL: aynı bileşen birbirinden bağımsız birçok kalemde
// geçebiliyor. Bu bir çevrim değil ve engellenmiyor — poşet de kutu da aynı
// etiketi kullanabilir.
type ComponentGraph map[string][]string

// CyclePath, bir bileşen satırı eklenirse doğacak çevrimin yolunu döndürür.
//
// target:    reçetesine satır eklenen kalem
// component: eklenmek istenen bileşen
// graph:     o satıcının mevcut çizgesi
//
// Çevrim yoksa boş dilim döner. Varsa yol hedeften başlayıp hedefe dönüyor:
//
//	Granul -> Poset -> Bobin -> Granul
//
// Dönen değer KALEM KİMLİKLERİ; adlar bu katmanda bilinmiyor. Hata mesajını
// kuran taraf (application) kimlikleri ada çevirip ErrComponentCycle'u
// çağırıyor. Böylece domain ad çözmek için depoya bakmak zorunda kalmıyor.
//
// ADR-0041 bu kontrolün nerede duracağını koda bırakmıştı; domain seçildi
// çünkü spec kullanıcıya çevrimin HANGİ KALEMLERDEN GEÇTİĞİNİ göstermeyi
// istiyor. Veritabanı tetikleyicisi bunu üretemiyor: ya genel bir kısıt
// hatası veriyor ya da içine Türkçe mesaj ve kalem adı gömmek gerekiyor.
func CyclePath(target, component string, graph ComponentGraph) []string {
	if target == component {
		return []string{target, target}
	}

	seen := map[string]struct{}{}
	path := []string{target, component}

	// descend, node'den aşağı inerek hedefe varılıp varılamadığını söyler.
	// Varılırsa path, o ana kadar inilen zinciri taşıyor.
	var descend func(node string) bool
	descend = func(node string) bool {
		if node == target {
			return true
		}
		if _, exists := seen[node]; exists {
			return false
		}
		seen[node] = struct{}{}
		for _, child := range graph[node] {
			path = append(path, child)
			if descend(child) {
				return true
			}
			path = path[:len(path)-1]
		}
		return false
	}

	if descend(component) {
		return path
	}
	return nil
}

// Subtree, bir kalemin dolaylı olarak içerdiği bütün kalemleri döndürür.
//
// Çevrim kontrolü ve "bu bileşeni silince ne etkilenir" sorusu bunu
// kullanıyor. Aynı bileşen birden çok yoldan geçebildiği için tekrar
// ziyaret edilen düğüm atlanıyor.
func Subtree(root string, graph ComponentGraph) []string {
	seen := map[string]struct{}{}
	out := []string{}

	var descend func(string)
	descend = func(node string) {
		for _, child := range graph[node] {
			if _, exists := seen[child]; exists {
				continue
			}
			seen[child] = struct{}{}
			out = append(out, child)
			descend(child)
		}
	}
	descend(root)
	return out
}
