(page) => {
  const text = (node) => (node.textContent || '').trim().toLowerCase();
  const label = (node) => (node.getAttribute('aria-label') || node.getAttribute('title') || '').trim().toLowerCase();
  const usable = (node) =>
    node.getClientRects().length > 0 &&
    !node.disabled &&
    node.getAttribute('aria-disabled') !== 'true' &&
    !node.closest('header, footer, [class*=carousel], [class*=slider], [class*=swiper]');
  const buttons = [...document.querySelectorAll('button, a, [role=button]')].filter(usable);

  const besideCurrent = (node) => {
    let box = node.parentElement;
    for (let level = 0; box && level < 3; level++, box = box.parentElement) {
      if ([...box.querySelectorAll('button, a, span, [role=button]')].some((other) => text(other) === String(page))) {
        return true;
      }
    }
    return false;
  };
  const more = ['load more', 'show more', 'view more', 'see more', 'もっと見る', 'さらに表示', 'আরও দেখুন'];
  const next = ['next', 'next page', 'go to next page', '次', '次へ', '次のページ', '›', '»', '>'];

  const target =
    buttons.find((node) => text(node) === String(page + 1) && besideCurrent(node)) ||
    buttons.find((node) => more.some((phrase) => text(node).startsWith(phrase))) ||
    buttons.find((node) => next.includes(text(node)) || next.includes(label(node)));
  if (target) {
    target.click();
  } else {
    window.scrollTo(0, document.documentElement.scrollHeight);
  }
}
