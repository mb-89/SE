// The page of a form (PG2.3): Save writes this page to a file again, or sends it to SE, which shows it on this computer (IF4.h).
// The widgets keep the answers in the page already.
(() => {
  const start = () => {
    const main = document.querySelector('main'), act = document.getElementById('se-act'), says = document.getElementById('se-says');
    // What a file holds: the page without what a script drew into it, for the scripts draw it again.
    const whole = () => {
      const page = document.documentElement.cloneNode(true);
      for (const w of page.querySelectorAll('.dictate-wrap')) {
        const f = w.querySelector('textarea,input');
        f.removeAttribute('style');
        w.replaceWith(f);
      }
      page.querySelector('#se-dictate-css')?.remove();
      page.querySelector('#se-says').textContent = '';
      return '<!doctype html>\n' + page.outerHTML;
    };
    // SE gets the page. Where it does not answer, the page is saved as a file, so nothing that was typed is lost.
    const send = async () => {
      act.disabled = true;
      says.textContent = 'Saving.';
      try {
        const got = await fetch(location.href, {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({page: whole()})});
        if (!got.ok) throw new Error(String(got.status));
        const now = await got.json();
        says.textContent = [now.text, ...(now.lines ?? [])].join('\n');
        act.disabled = !now.open;
      } catch {
        act.disabled = false;
        says.textContent = 'SE does not answer. Press Save again to keep your answers in a file.';
        delete main.dataset.send; // the next Save makes the file, also where the person closed the dialog
        await save();
        if (says.textContent.startsWith('Saved')) says.textContent += ' SE does not answer, so your answers are in this file: put it into the chat.';
      }
    };
    let file; // the file that the person chose at the first Save
    const save = async () => {
      let here = '';
      try { here = decodeURIComponent(location.pathname.split('/').pop()); } catch { /* a name of its own then */ }
      const name = here.endsWith('.html') ? here : main.dataset.page + '.html';
      if (window.showSaveFilePicker) {
        try {
          file ??= await window.showSaveFilePicker({suggestedName: name, types: [{accept: {'text/html': ['.html']}}]});
          const out = await file.createWritable();
          await out.write(whole());
          await out.close();
          says.textContent = 'Saved.';
          return;
        } catch (e) {
          if (e.name === 'AbortError') return;
          file = undefined; // the browser does not allow it here: a download goes everywhere
        }
      }
      const a = document.createElement('a');
      a.href = URL.createObjectURL(new Blob([whole()], {type: 'text/html'}));
      a.download = name;
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
      says.textContent = 'Saved in your downloads.';
    };
    act.addEventListener('click', () => 'send' in main.dataset && location.hostname === '127.0.0.1' ? send() : save());
    const who = document.getElementById('se-who'), comment = document.getElementById('se-comment');
    who.addEventListener('input', () => { who.setAttribute('value', who.value); says.textContent = ''; }); // the file holds what the page holds
    comment.addEventListener('input', () => { comment.textContent = comment.value; says.textContent = ''; });
    document.querySelector('.se-form').addEventListener('input', () => { says.textContent = ''; });
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
