// The contents rail of a case or chapter: marks the section being read.
const links = [...document.querySelectorAll(".rail-toc a[href^='#']")];
const heads = links.map((a) => document.getElementById(a.hash.slice(1))).filter(Boolean);
if (heads.length) {
  let ticking = false;
  const mark = () => {
    ticking = false;
    const line = innerHeight * 0.3;
    let cur = 0;
    heads.forEach((h, i) => { if (h.getBoundingClientRect().top <= line) cur = i; });
    links.forEach((a, i) => {
      if (i === cur) a.setAttribute("aria-current", "location");
      else a.removeAttribute("aria-current");
    });
  };
  addEventListener("scroll", () => { if (!ticking) { ticking = true; requestAnimationFrame(mark); } }, { passive: true });
  mark();
}

// Chart readouts: every bar, cell and point in a chart carries data-tip;
// pointing at one (or tapping it) shows its exact figure beside it.
const figs = document.querySelectorAll(".case-fig");
if (figs.length) {
  const tip = document.createElement("div");
  tip.className = "fig-tip";
  tip.setAttribute("role", "status");
  tip.hidden = true;
  document.body.append(tip);
  let on = null;
  const show = (el, x, y) => {
    if (on && on !== el) on.classList.remove("is-on");
    on = el;
    el.classList.add("is-on");
    tip.textContent = el.dataset.tip;
    tip.hidden = false;
    const w = tip.offsetWidth, h = tip.offsetHeight;
    const left = Math.min(Math.max(8, x - w / 2), innerWidth - w - 8);
    const top = y - h - 14 < 8 ? y + 18 : y - h - 14;
    tip.style.translate = `${Math.round(left)}px ${Math.round(top)}px`;
  };
  const hide = () => {
    if (on) on.classList.remove("is-on");
    on = null;
    tip.hidden = true;
  };
  figs.forEach((fig) => {
    fig.addEventListener("pointermove", (e) => {
      const el = e.target.closest("[data-tip]");
      if (el) show(el, e.clientX, e.clientY);
      else hide();
    });
    fig.addEventListener("pointerleave", hide);
    // A tap has no hover: it shows the readout for the mark tapped.
    fig.addEventListener("pointerdown", (e) => {
      const el = e.target.closest("[data-tip]");
      if (el) show(el, e.clientX, e.clientY);
    });
  });
  addEventListener("scroll", hide, { passive: true });
}
