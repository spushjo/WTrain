"""Convert captured PNGs to WebP q85, longest side <= 1920. Full pages also get native-scale tiles
(first two viewport-tall segments) in pages/segments/. Usage: python3 -I convert.py <png_dir> <pages_dir> [viewport_h_map]"""
import sys, os
from PIL import Image
Image.MAX_IMAGE_PIXELS = None
src, dst = sys.argv[1], sys.argv[2]
seg = os.path.join(dst, 'segments'); os.makedirs(seg, exist_ok=True)
def vh(w): return 844 if w <= 430 else 1000
for f in sorted(os.listdir(src)):
    if not f.endswith('.png'): continue
    p = os.path.join(src, f); name = f[:-4]
    im = Image.open(p).convert('RGB'); w, h = im.size
    o = im.copy(); o.thumbnail((1920, 1920), Image.LANCZOS); o.save(os.path.join(dst, name + '.webp'), 'WEBP', quality=85, method=6)
    if h > vh(w) * 1.2:
        for i in range(2):
            top = i * vh(w)
            if top >= h: break
            t = im.crop((0, top, w, min(h, top + vh(w)))); t.thumbnail((1920, 1920), Image.LANCZOS)
            t.save(os.path.join(seg, f'{name}--s{i + 1}.webp'), 'WEBP', quality=85, method=6)
    os.remove(p); print('converted', name, w, h)
