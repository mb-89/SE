// The page of a form (PG2.3): Send where SE serves it, Save in a file. The widgets keep the answers in the page already.
(() => {
  const start = () => {
    const main = document.querySelector('main'), act = document.getElementById('se-act'), says = document.getElementById('se-says');
    const file = document.getElementById('se-file');
    const say = (text, bad) => { says.textContent = text; says.className = bad ? 'bad' : ''; };
    const served = () => main.dataset.mode === 'send';
    // What a file holds: the page without what a script drew into it, and with nothing of the address of SE.
    const whole = () => {
      const page = document.documentElement.cloneNode(true);
      for (const w of page.querySelectorAll('.dictate-wrap')) {
        const f = w.querySelector('textarea,input');
        f.removeAttribute('style');
        w.replaceWith(f);
      }
      page.querySelector('#se-dictate-css')?.remove();
      const m = page.querySelector('main');
      m.dataset.mode = 'file';
      m.querySelector('#se-act').textContent = 'Save';
      m.querySelector('#se-act').removeAttribute('disabled');
      m.querySelector('#se-says').textContent = 'Not saved yet.';
      m.querySelector('#se-says').className = '';
      return '<!doctype html>\n' + page.outerHTML;
    };
    const save = async () => {
      const text = whole(), here = decodeURIComponent(location.pathname.split('/').pop() || '');
      const name = here.endsWith('.html') ? here : main.dataset.page + '.html';
      if (window.showSaveFilePicker) {
        try {
          const out = await (await window.showSaveFilePicker({suggestedName: name, types: [{accept: {'text/html': ['.html']}}]})).createWritable();
          await out.write(text);
          await out.close();
          say('Saved in the file. Send it back by any channel.');
          return;
        } catch (e) {
          if (e.name === 'AbortError') return;
        }
      }
      const a = document.createElement('a');
      a.href = URL.createObjectURL(new Blob([text], {type: 'text/html'}));
      a.download = name;
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
      say('Saved as ' + name + ' in your downloads. Send it back by any channel.');
    };
    const send = async () => {
      act.disabled = true;
      say('Sending …');
      try {
        const answer = await fetch(location.pathname + '/send' + location.search, {method: 'POST', headers: {'Content-Type': 'application/json'},
          body: JSON.stringify({page: whole(), to: file ? file.value.trim() : ''})});
        if (!answer.ok) throw new Error(answer.status);
        const got = await answer.json();
        if (got.item) {
          const at = new URL(location);
          at.searchParams.set('item', got.item);
          history.replaceState(null, '', at);
        }
        if (!got.page) { act.disabled = false; say(got.says, true); return; }
        delete window.SEDictate; // the window stays, and the new page needs its microphones
        document.open();
        document.write(got.page);
        document.close();
      } catch (e) {
        main.dataset.mode = 'file';
        act.disabled = false;
        act.textContent = 'Save';
        say('SE does not answer. Press Save: your answers stay in the file.', true);
      }
    };
    act.addEventListener('click', () => (served() ? send() : save()));
    document.querySelector('.se-form').addEventListener('input', () => { if (!served()) say('Not saved yet.'); });
    document.querySelector('.se-form [aria-invalid]')?.scrollIntoView({block: 'center'});
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
