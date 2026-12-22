const section = document.querySelector('#location');
const form = section.closest('form');
const { compartilhar, latitude, longitude } = form.elements;
const statusText = document.querySelector('#position');
const send = form.querySelector('button');
const initial = statusText.textContent;
let request = 0;
section.hidden = false;
compartilhar.addEventListener('change', () => {
  const current = ++request;
  latitude.value = longitude.value = '';
  send.disabled = compartilhar.checked;
  statusText.textContent = initial;
  if (!compartilhar.checked) return;

  const failed = () => {
    if (current !== request) return;
    compartilhar.checked = false;
    send.disabled = false;
    statusText.textContent = 'Localização indisponível. Você pode enviar apenas a mensagem.';
  };
  if (!navigator.geolocation || !window.isSecureContext) return failed();
  statusText.textContent = 'Obtendo localização… Desmarque para cancelar.';
  navigator.geolocation.getCurrentPosition(({ coords }) => {
    if (current !== request || !compartilhar.checked) return;
    latitude.value = coords.latitude.toFixed(5);
    longitude.value = coords.longitude.toFixed(5);
    statusText.textContent = 'Sua localização será enviada com a mensagem. Desmarque para remover.';
    send.disabled = false;
  }, failed, { timeout: 10000 });
});
