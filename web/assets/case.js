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
