import io, re, sys

def bloklari_cikar(yol):
    src = io.open(yol, encoding='utf-8', newline='').read()
    lines = src.split('\n')
    out = {}
    i = 0
    while i < len(lines):
        m = re.match(r'^(type|func|const|var) ([A-Za-z]+)', lines[i])
        if m:
            ad = m.group(2)
            bas = i
            while bas > 0 and lines[bas-1].lstrip().startswith('//'):
                bas -= 1
            if lines[i].rstrip().endswith('{') or lines[i].rstrip().endswith('('):
                son = i; d = 0
                while son < len(lines):
                    d += lines[son].count('{') - lines[son].count('}')
                    d += lines[son].count('(') - lines[son].count(')')
                    son += 1
                    if d <= 0 and son > i:
                        break
            else:
                son = i + 1
            out[ad] = '\n'.join(lines[bas:son])
            i = son
        else:
            i += 1
    return out

port = bloklari_cikar('modules/catalog/internal/application/port.go')
resp = bloklari_cikar('modules/catalog/internal/application/response.go')
tum = {}
tum.update(resp); tum.update(port)

gerek = sys.argv[1].split(',')
eksik = [g for g in gerek if g not in tum]
print("EKSIK:", ' '.join(eksik) if eksik else "yok")
parcalar = [tum[g] for g in gerek if g in tum]
io.open(sys.argv[2],'w',encoding='utf-8',newline='').write('\n\n'.join(parcalar)+'\n')
print("yazildi:", len(parcalar))
