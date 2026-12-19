"""Turn timestamped screencast frames into a <=10 s VP9 .webm (constant 30 fps, frames held for their real duration)
and a key-frame strip (8 frames). Usage: python3 -I assemble_motion.py <scratch_motion_dir> <raw_motion_dir> <out_motion_dir>"""
import sys, os, json, subprocess
from PIL import Image
src, raw, out = sys.argv[1:4]
os.makedirs(os.path.join(out, 'strips'), exist_ok=True); os.makedirs(os.path.join(out, 'clips'), exist_ok=True)
for key in sorted(os.listdir(src)):
    jf = os.path.join(raw, key + '.json')
    if not os.path.exists(jf): continue
    rec = json.load(open(jf)); fr = rec.get('frames', [])
    if len(fr) < 2: print('skip', key, len(fr)); continue
    d = os.path.join(src, key)
    lst = os.path.join(d, 'concat.txt'); total = 0
    with open(lst, 'w') as f:
        for i, x in enumerate(fr):
            nxt = fr[i + 1]['t'] if i + 1 < len(fr) else x['t'] + 0.5
            dur = max(0.001, min(nxt - x['t'], 10 - total))
            if total >= 10: break
            f.write(f"file '{os.path.join(d, x['name'])}'\nduration {dur:.4f}\n"); total += dur
        f.write(f"file '{os.path.join(d, x['name'])}'\n")
    w = Image.open(os.path.join(d, fr[0]['name'])).width
    scale = 'scale=trunc(min(iw\\,1280)/2)*2:-2'
    clip = os.path.join(out, 'clips', key + '.webm')
    subprocess.run(['ffmpeg', '-y', '-loglevel', 'error', '-f', 'concat', '-safe', '0', '-i', lst, '-vf', scale + ',fps=30', '-c:v', 'libvpx-vp9', '-b:v', '0', '-crf', '38', '-row-mt', '1', '-deadline', 'good', '-cpu-used', '4', '-t', '10', clip], check=True)
    # strip: 8 frames spread over the clip, each scaled to 360 px wide
    idx = [round(i * (len(fr) - 1) / 7) for i in range(8)] if len(fr) >= 8 else list(range(len(fr)))
    ims = []
    for i in idx:
        im = Image.open(os.path.join(d, fr[i]['name'])).convert('RGB'); im.thumbnail((360, 640)); ims.append((im, fr[i]['t']))
    W = sum(im.width for im, _ in ims) + 6 * (len(ims) - 1); H = max(im.height for im, _ in ims)
    strip = Image.new('RGB', (W, H), (255, 0, 255)); x = 0
    for im, t in ims: strip.paste(im, (x, 0)); x += im.width + 6
    strip.thumbnail((1920, 1920)); strip.save(os.path.join(out, 'strips', key + '.webp'), 'WEBP', quality=85)
    json.dump([round(t, 3) for _, t in ims], open(os.path.join(out, 'strips', key + '.times.json'), 'w'))
    print('clip', key, len(fr), 'frames', round(total, 2), 's', os.path.getsize(clip) // 1024, 'KB')
