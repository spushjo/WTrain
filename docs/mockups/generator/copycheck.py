import re, sys, json
from html.parser import HTMLParser
import os
HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(HERE, '../../..'))
sys.path.insert(0, HERE)
import screens
def flat(d):
    for v in d.values():
        if isinstance(v, dict):
            yield from flat(v)
        else:
            yield v
vals = []
for v in flat(json.load(open(os.path.join(REPO, 'internal/i18n/translation/en-US.json')))):
    vals += v.split(' | ')
pats = []
for v in vals:
    p = re.escape(v)
    p = re.sub(r'\\\{[a-z0-9_]+\\\}', '.+?', p)
    pats.append(re.compile('^' + p + '$'))
class P(HTMLParser):
    def __init__(s): super().__init__(); s.t=[]; s.skip=0; s.attrs=[]
    def handle_starttag(s,tag,a):
        if tag in ('svg','style','script'): s.skip+=1
        for k,v in a:
            if k in ('aria-label','placeholder') and v: s.attrs.append(v)
    def handle_endtag(s,tag):
        if tag in ('svg','style','script'): s.skip-=1
    def handle_data(s,d):
        if not s.skip and d.strip(): s.t.append(d.strip())
DATA = re.compile(r'^([\d:.,+−\- →·]+|[A-Z][a-z]+ \d+|Set \d+|WTrain|Pull-up|Bar dip|Plank|Pistol squat|Bench press|Muscle-up|kg|reps|sets|min|days|seconds in 3 sets|Europe/.*|Atlantis|owner|correct horse.*|wtr_.*|Home Assistant|Backup script|Old phone|CI import|Hotel gym\. Felt strong\.|Chrome on macOS|Safari on iPhone|English \(US\)|.*December.*|.*November.*|Sunday, December 20|\d+ PM|\d+:\d+ [AP]M|Week of .*|—|Accent|Classic|Contrast|Ember|Can.t change once you have logged sets\.)$')
miss = {}
ids = [e['id'] for e in json.load(open(os.environ.get('WTRAIN_COVERAGE', 'coverage.json')))['entries']]
for i in ids:
    p = P(); p.feed(screens.render(i))
    for t in p.t + p.attrs:
        if DATA.match(t) or any(x.match(t) for x in pats): continue
        miss.setdefault(t, []).append(i)
for t, w in sorted(miss.items()): print(repr(t), len(w), w[0])
