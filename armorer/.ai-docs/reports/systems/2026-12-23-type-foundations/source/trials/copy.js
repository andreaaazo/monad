(() => {
  const p = document.querySelector("#setup pre");
  const r = document.createRange();
  r.selectNodeContents(p);
  const s = getSelection();
  s.removeAllRanges();
  s.addRange(r);
  return JSON.stringify({
    copied: s.toString(),
    scripts: document.scripts.length,
  });
})();
