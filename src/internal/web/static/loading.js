// Keep the live region empty for fast requests and share it across overlapping actions.
const startLoading = (() => {
  const status = document.getElementById('action-status');
  const pending = new Set();
  let delay;

  function start(message) {
    const finish = () => {
      if (!pending.delete(finish) || pending.size) return;
      clearTimeout(delay);
      status.textContent = '';
    };
    if (!pending.size) {
      delay = setTimeout(() => { status.textContent = message; }, 180);
    }
    pending.add(finish);
    return finish;
  }

  let resetNavigation;
  function navigate(message, form) {
    resetNavigation?.();
    const finish = start(message);
    form?.setAttribute('aria-busy', 'true');
    // A stopped native navigation may leave the original document open.
    const timeout = setTimeout(reset, 30000);
    function reset() {
      clearTimeout(timeout);
      form?.removeAttribute('aria-busy');
      finish();
      resetNavigation = null;
    }
    resetNavigation = reset;
  }

  window.addEventListener('submit', event => {
    if (event.defaultPrevented) return;
    const form = event.target;
    if (form.getAttribute('aria-busy') === 'true') {
      event.preventDefault();
      return;
    }
    // Disabling the clicked button here would omit its name/value from the POST.
    navigate(form.method === 'get' ? 'Buscando…' : 'Processando…', form);
  });

  window.addEventListener('click', event => {
    if (event.defaultPrevented || event.button !== 0 || event.metaKey ||
        event.ctrlKey || event.shiftKey || event.altKey) return;
    const link = event.target.closest('a[href]');
    if (!link || link.hasAttribute('download') || link.target ||
        link.origin !== location.origin || link.closest('[hx-boost="true"]')) return;
    if (link.pathname === location.pathname && link.search === location.search) return;
    navigate('Carregando…');
  });

  document.addEventListener('htmx:beforeSend', event => {
    event.detail.xhr.addEventListener('loadend', start('Carregando…'), { once: true });
  });

  window.addEventListener('pagehide', () => {
    resetNavigation?.();
    for (const finish of pending) finish();
  });
  return start;
})();
