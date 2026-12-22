const draft = document.querySelector('#draft');
const preview = document.querySelector('#preview');
const fields = document.querySelector('#fields');
const photo = document.querySelector('#photo');
const thumbnail = document.querySelector('#thumbnail');
const removePhoto = document.querySelector('#remove-photo');

function clearPhoto() {
  if (thumbnail.src.startsWith('blob:')) URL.revokeObjectURL(thumbnail.src);
  thumbnail.removeAttribute('src');
  thumbnail.hidden = removePhoto.hidden = true;
  photo.setCustomValidity('');
}

photo.onchange = () => {
  const file = photo.files[0];
  clearPhoto();
  if (!file) return;
  if (!['image/jpeg', 'image/png'].includes(file.type) || file.size > 5 * 1024 * 1024) {
    photo.setCustomValidity('Escolha uma foto PNG ou JPEG de até 5 MB.');
    photo.reportValidity();
    return;
  }
  thumbnail.src = URL.createObjectURL(file);
  thumbnail.hidden = removePhoto.hidden = false;
};
removePhoto.onclick = () => {
  photo.value = '';
  clearPhoto();
  photo.focus();
};

function addField(name = '', kind = 'text') {
  const field = document.querySelector('#field').content.firstElementChild.cloneNode(true);
  const label = field.querySelector('.label');
  const type = field.querySelector('select');
  const value = field.querySelector('.value');
  label.value = name;
  type.value = kind;
  type.onchange = () => {
    value.type = type.value === 'phone' ? 'tel' : type.value;
    value.placeholder = { phone: '+55 11 99999-9999', url: 'https://', text: 'Até 200 caracteres' }[type.value];
    value.removeAttribute('pattern');
    value.removeAttribute('maxlength');
    if (type.value === 'phone') value.pattern = String.raw`\+[0-9][0-9\s\-\(\)]{6,24}`;
    if (type.value === 'url') value.pattern = 'https?://.+';
    if (type.value === 'text') value.maxLength = 200;
  };
  type.onchange();
  field.querySelector('.remove').onclick = () => {
    field.remove();
    document.querySelector('#add').focus();
  };
  fields.append(field);
  if (!name) label.focus();
}

if (Number(fields.dataset.revision)) {
  for (const item of JSON.parse(fields.dataset.fields) || []) {
    addField(item.Label, item.Kind);
    const field = fields.lastElementChild;
    field.querySelector('.value').value = item.Value;
    field.querySelector('input[type=checkbox]').checked = item.Public;
  }
} else if (fields.dataset.model === 'pet') addField('Telefone', 'phone');
else if (fields.dataset.model === 'produto') addField('Número de série');
document.querySelector('#add').onclick = () => addField();

draft.onsubmit = event => {
  event.preventDefault();
  const image = preview.querySelector('img');
  image.hidden = thumbnail.hidden;
  if (!image.hidden) image.src = thumbnail.src;
  const title = preview.querySelector('h1');
  title.textContent = document.querySelector('#description').value;
  const list = preview.querySelector('dl');
  list.replaceChildren();
  for (const field of fields.children) {
    if (!field.querySelector('input[type=checkbox]').checked) continue;
    const term = document.createElement('dt');
    term.textContent = field.querySelector('.label').value;
    const detail = document.createElement('dd');
    const value = field.querySelector('.value');
    if (value.type === 'text') {
      detail.textContent = value.value;
    } else {
      const link = document.createElement('a');
      link.rel = 'noreferrer';
      if (value.type === 'tel') {
        link.className = 'btn btn-primary';
        link.href = 'tel:' + value.value;
        link.textContent = 'Ligar · ' + value.value;
      } else {
        const url = new URL(value.value);
        if (!['https:', 'http:'].includes(url.protocol)) continue;
        link.href = url.href;
        link.textContent = value.value;
      }
      detail.append(link);
    }
    list.append(term, detail);
  }
  draft.hidden = true;
  preview.hidden = false;
  title.focus({preventScroll:true});
  window.scrollTo(0, 0);
};

document.querySelector('#edit').onclick = () => {
  preview.hidden = true;
  draft.hidden = false;
  document.querySelector('#description').focus({preventScroll:true});
  window.scrollTo(0, 0);
};

const publish = document.querySelector('#publish');
if (publish) publish.onclick = async () => {
  const error = document.querySelector('#error');
  error.textContent = '';
  const data = new FormData();
  data.set('description', document.querySelector('#description').value);
  data.set('revision', fields.dataset.revision);
  data.set('fields', JSON.stringify(Array.from(fields.children, field => ({
    Label: field.querySelector('.label').value,
    Kind: field.querySelector('select').value,
    Value: field.querySelector('.value').value,
    Public: field.querySelector('input[type=checkbox]').checked
  }))));
  if (photo.files[0]) data.set('photo', photo.files[0]);
  data.set('keep', String(!thumbnail.hidden));
  const path = '/minhas/' + fields.dataset.id;
  publish.disabled = true;
  const finish = startLoading('Publicando…');
  try {
    const response = await fetch(path + '/editar', { method: 'POST', body: data });
    if (response.redirected) {
      error.textContent = 'Sessão expirada. Recupere o acesso em outra aba e tente novamente.';
    } else if (response.status === 204) {
      location.replace(path);
    } else {
      error.textContent = [400, 409].includes(response.status)
        ? await response.text() : 'Não foi possível publicar. Confira os dados e tente novamente.';
    }
  } catch {
    error.textContent = 'Verifique a conexão e tente novamente.';
  } finally {
    finish();
    publish.disabled = false;
  }
};
