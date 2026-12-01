const $ = id => document.getElementById(id);
const input = $('url'), go = $('go'), statusLine = $('status'), body = document.body;

// state drives the guinea pig's face and the note color
function say(text, state = '') {
  statusLine.textContent = text;
  body.dataset.state = state;
}

function highlight() {
  let host = '';
  try { host = new URL(input.value.trim()).hostname; } catch {}
  let found = false;
  document.querySelectorAll('li[data-hosts]').forEach(li => {
    const match = li.dataset.hosts.split(' ').some(d => host === d || host.endsWith('.' + d));
    li.toggleAttribute('data-active', match);
    found ||= match;
  });
  body.toggleAttribute('data-ready', found);
}

input.addEventListener('input', () => {
  highlight();
  if (!go.disabled) say('');
});

// clipboard read only exists on https/localhost
$('paste').hidden = !navigator.clipboard?.readText;
$('paste').addEventListener('click', async () => {
  try {
    input.value = (await navigator.clipboard.readText()).trim();
    highlight();
    if (!go.disabled) say('');
  } catch { say('Não consegui ler a área de transferência. Use Ctrl+V.', 'error'); }
  input.focus();
});

$('form').addEventListener('submit', async event => {
  event.preventDefault();
  go.disabled = true;
  go.textContent = 'Mastigando…';
  say('Nham, nham… isso pode levar alguns minutos.', 'busy');
  try {
    const response = await fetch('/api/download', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url: input.value.trim() }),
    });
    if (!response.ok) throw new Error((await response.json()).error);
    const encoded = response.headers.get('Content-Disposition')?.split("''")[1];
    // shortcut: the file passes through browser memory; switch to a download token if huge files fail
    const blob = await response.blob();
    const link = document.createElement('a');
    link.href = URL.createObjectURL(blob);
    link.download = encoded ? decodeURIComponent(encoded) : 'video.mp4';
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 60000);
    say('Pronto! O vídeo está nos seus downloads.', 'ok');
  } catch (error) {
    // TypeError = network failure
    say(error instanceof TypeError ? 'Sem conexão com o servidor.' : error.message, 'error');
  } finally {
    go.disabled = false;
    go.textContent = 'Baixar';
  }
});
