// Runs in the page: frequency inventory of computed styles over visible elements (first maxY px of the page).
// Returns counts with up to 3 example "tag.class" descriptors for each value.
(maxY) => {
  const inv = { color: {}, background: {}, border: {}, type: {}, spacing: {}, gap: {}, radius: {}, shadow: {}, opacity: {}, backdrop: {}, transition: {}, zindex: {} };
  const ex = (el) => el.tagName.toLowerCase() + '.' + ([...el.classList].filter((c) => /[a-z]-|^[a-z]+$/.test(c) && !/^[A-Za-z0-9_-]{8}$/.test(c)).slice(0, 2).join('.') || [...el.classList].slice(0, 1).join('.'));
  const add = (bucket, key, el) => { if (!key) return; const b = inv[bucket]; const e = b[key] || (b[key] = { n: 0, ex: [] }); e.n++; const d = ex(el); if (e.ex.length < 3 && !e.ex.includes(d)) e.ex.push(d); };
  const hasText = (el) => [...el.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim());
  for (const el of document.querySelectorAll('body *')) {
    const r = el.getBoundingClientRect(); if (!r.width || !r.height) continue; if (r.y + scrollY > maxY) continue;
    const cs = getComputedStyle(el); if (cs.visibility === 'hidden' || cs.display === 'none') continue;
    if (hasText(el)) {
      add('color', 'text ' + cs.color, el);
      add('type', `${cs.fontFamily.split(',')[0].replace(/"/g, '')} ${cs.fontSize}/${cs.lineHeight} w${cs.fontWeight} ls${cs.letterSpacing}${cs.textTransform !== 'none' ? ' ' + cs.textTransform : ''}`, el);
    }
    if (cs.backgroundColor !== 'rgba(0, 0, 0, 0)') add('background', cs.backgroundColor, el);
    if (cs.backgroundImage !== 'none' && !cs.backgroundImage.startsWith('url')) add('background', cs.backgroundImage.slice(0, 160), el);
    for (const s of ['Top', 'Right', 'Bottom', 'Left']) { const w = cs['border' + s + 'Width']; if (w !== '0px' && cs['border' + s + 'Style'] !== 'none') add('border', `${s.toLowerCase()} ${w} ${cs['border' + s + 'Style']} ${cs['border' + s + 'Color']}`, el); }
    for (const p of ['paddingTop', 'paddingRight', 'paddingBottom', 'paddingLeft', 'marginTop', 'marginRight', 'marginBottom', 'marginLeft']) { const v = cs[p]; if (v !== '0px' && v !== 'auto') add('spacing', `${p.replace(/(Top|Right|Bottom|Left)/, '')} ${v}`, el); }
    for (const p of ['rowGap', 'columnGap']) { const v = cs[p]; if (v !== 'normal' && v !== '0px') add('gap', v, el); }
    const rad = [cs.borderTopLeftRadius, cs.borderTopRightRadius, cs.borderBottomRightRadius, cs.borderBottomLeftRadius]; if (rad.some((x) => x !== '0px')) add('radius', [...new Set(rad)].join(' '), el);
    if (cs.boxShadow !== 'none') add('shadow', cs.boxShadow, el);
    if (cs.opacity !== '1') add('opacity', cs.opacity, el);
    if (cs.backdropFilter !== 'none') add('backdrop', cs.backdropFilter, el);
    if (cs.transitionDuration !== '0s') add('transition', cs.transition.slice(0, 200), el);
    if (cs.zIndex !== 'auto' && cs.position !== 'static') add('zindex', cs.zIndex + ' ' + cs.position, el);
  }
  return inv;
}
