"""Phase 3b: three hi-fi directions each for Today and Log, built only from v2 system blocks.
A = the feed the system was built for (chosen). B = dense list. C = one focused task."""
from screens import *


def today_b():
    rows = [("Pull-up", "9", "Last: Dec 11, 39 reps", True), ("Bar dip", "17", "Last: Dec 3, 42 reps", False), ("Plank", "19", "Last: Dec 1, 3:10", False)]
    lis = ""
    for n, d, l, nxt in rows:
        lis += (f'<li class="since-list__item"><span><span class="since-list__name">{n}</span>{" " + badge("next", "next") if nxt else ""}<br><span class="since-list__last">{l}</span></span>'
                f'<span class="since-list__days">{d}<span class="since-list__days-unit">days</span></span></li>')
    hero = panel(stat("Target for today", "40", "reps in 5 sets", hero=True) + target_sets([9, 8, 8, 8, 7]),
                 "Next: Pull-up", "9 days since last time", footer=btn("Start pull-up", "primary", "large") + btn("Choose another", "minimal", "large"), mod="hero")
    sl = panel(f'<ul class="since-list">{lis}</ul>', "Since last trained", link=link("All exercises"))
    ins = panel('<ul class="insight-list"><li class="insight-list__item insight-list__item--pr"><span class="insight-list__icon">' + ic("new-best")
                + '</span><span class="insight-list__text"><a class="insight-list__headline" href="#">2 new bests in the last 14 days</a></span></li></ul>', "What changed")
    wk = weekly_panel(rail=False)
    grid = f'<div style="display:grid;grid-template-columns:repeat(2, minmax(0, 1fr));gap:var(--space-8)">{sl}{ins}</div>'
    return shell(page_header("Today", TODAY_EYEBROW, compact=True) + hero + sl + ins + wk, active="today")


def today_c():
    hero = (f'<section class="panel panel--hero" style="min-height:560px;display:flex;flex-direction:column;justify-content:center;gap:var(--space-24)">'
            f'<div class="panel__header"><h2 class="panel__title">Next: Pull-up</h2><span class="panel__meta">9 days since last time</span></div>'
            f'<div class="panel__body" style="display:flex;flex-direction:column;gap:var(--space-16)">{stat("Target for today", "40", "reps in 5 sets", hero=True)}'
            f'<p class="trend-note__text">Last time 39. One more rep than that.</p>{target_sets([9, 8, 8, 8, 7])}</div>'
            f'<div class="panel__footer">{btn("Start pull-up", "primary", "large", block=True)}{btn("Choose another", "minimal", "large", block=True)}</div></section>')
    more = panel('<ul class="token-list"><li class="token-list__item"><span class="token-list__text"><a class="token-list__name" href="#">What changed</a><span class="token-list__detail">2 new bests in the last 14 days</span></span></li>'
                 '<li class="token-list__item"><span class="token-list__text"><a class="token-list__name" href="#">Since last trained</a><span class="token-list__detail">Pull-up 9 · Bar dip 17 · Plank 19</span></span></li>'
                 '<li class="token-list__item"><span class="token-list__text"><a class="token-list__name" href="#">Workouts per week</a><span class="token-list__detail">This week so far: 2. The outlined bar is a week that isn\'t over yet.</span></span></li></ul>')
    return shell(page_header("Today", TODAY_EYEBROW, compact=True) + hero + more, active="today")


def log_b():
    steppers = ""
    for i, (r, st) in enumerate([(9, "saved"), (8, "saved"), (8, "now"), (8, "up"), (7, "up")], 1):
        if st == "saved":
            steppers += set_row(i, r)
        else:
            steppers += f'<li class="set-list__item{" set-list__item--current" if st == "now" else ""}" style="padding:var(--space-8) 0">{stepper(f"Set {i} reps", r, "reps", compact=True)}</li>'
    body = panel(f'<ol class="set-list">{steppers}</ol>', "Sets")
    return shell(page_header("Pull-up", "Workout · target 40 reps", actions=btn("Finish", "ghost", "large"), compact=True) + body + panel(rir()), focused=True,
                 bottom=rest_timer(2, "1:42") + action_bar(btn("Log set 3 · 8 reps", "primary", "large", block=True)))


def log_c():
    prog = ('<ol class="target-sets__list" aria-label="Sets" style="display:grid;grid-template-columns:repeat(5, minmax(0, 1fr));gap:var(--space-4)">'
            + "".join(f'<li class="target-sets__set"{" style=" + chr(34) + "background:var(--wt-accent-wash);color:var(--wt-accent-wash-ink)" + chr(34) if i <= 2 else ""}>'
                      f'<span class="target-sets__index">Set {i}</span><span class="target-sets__reps">{r}</span></li>' for i, r in enumerate([9, 8, 8, 8, 7], 1)) + "</ol>")
    big = (f'<section class="panel" style="min-height:420px;display:flex;flex-direction:column;justify-content:center;gap:var(--space-24)">'
           f'{stepper("Set 3 reps", 8, "reps", "Last time 39 in total")}{rir()}</section>')
    return shell(page_header("Pull-up", "Workout · target 40 reps", actions=btn("Finish", "ghost", "large"), compact=True) + panel(prog) + big, focused=True,
                 bottom=action_bar(btn("Log set 3 · 8 reps", "primary", "large", block=True)))


DIRS = [
    {"id": "today-A-feed", "title": "Today · A · Feed (chosen)", "row": "Today", "markup": today("default")},
    {"id": "today-B-dense", "title": "Today · B · Dense", "row": "Today", "markup": today_b()},
    {"id": "today-C-focus", "title": "Today · C · Focus", "row": "Today", "markup": today_c()},
    {"id": "log-A-feed", "title": "Log · A · Feed (chosen)", "row": "Log session", "markup": log("resting")},
    {"id": "log-B-table", "title": "Log · B · Inline steppers", "row": "Log session", "markup": log_b()},
    {"id": "log-C-focus", "title": "Log · C · Focus", "row": "Log session", "markup": log_c()},
]
