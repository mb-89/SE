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
      page.querySelector('#se-act').disabled = false; // also where a Save is under way
      delete page.querySelector('main').dataset.send; // a file sends nothing
      return '<!doctype html>\n' + page.outerHTML;
    };
    // What the person typed, and what of it SE or a file has. Words that are typed while a Save is under way are not in it.
    const who = document.getElementById('se-who'), comment = document.getElementById('se-comment');
    const typed = () => JSON.stringify([document.getElementById('se-answers')?.textContent, who.value, comment.value]);
    let kept = typed();
    // The page stands on what SE wrote from now on: the next Save, or the file, brings only what is new.
    const stand = (now) => {
      let home = document.querySelector('meta[name="se-home"]');
      if (!home) {
        home = document.createElement('meta');
        home.name = 'se-home';
        document.head.append(home);
      }
      home.content = now.home;
      document.querySelector('meta[name="se-hash"]').content = now.hash;
      document.getElementById('se-instance').textContent = now.instance;
    };
    // SE gets the page. Where it does not take it, the page makes a file too, so nothing that was typed is lost.
    const send = async () => {
      act.disabled = true;
      says.textContent = 'Saving.';
      const sent = typed(), said = comment.value;
      let why = 'SE does not answer.';
      try {
        const got = await fetch(location.href, {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({page: whole()})});
        if (got.status === 410) why = 'This form is closed: it is complete, or its time is over.';
        if (!got.ok) throw new Error(String(got.status));
        const now = await got.json();
        if (now.refused) {
          why = now.text;
          throw new Error('refused');
        }
        const more = typed() !== sent;
        if (now.home) stand(now);
        if (comment.value === said) comment.value = comment.textContent = ''; // it is a note now, and the next Save makes no second one
        if (now.home && !more) kept = typed();
        says.textContent = [now.text, ...(now.lines ?? []), ...(more ? ['You typed more since: press Save again.'] : [])].join('\n');
        act.disabled = !now.open && !more;
      } catch {
        act.disabled = false;
        says.textContent = why + ' Press Save again to keep your answers in a file.';
        const done = await save();
        if (done) says.textContent = why + ' Your answers are in this file: ' + done + '. Put it into the chat.';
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
          kept = typed();
          return file.name;
        } catch (e) {
          if (e.name === 'AbortError') return '';
          file = undefined; // the browser does not allow it here: a download goes everywhere
        }
      }
      const a = document.createElement('a');
      a.href = URL.createObjectURL(new Blob([whole()], {type: 'text/html'}));
      a.download = name;
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
      says.textContent = 'Saved in your downloads.';
      kept = typed();
      return name + ' in your downloads';
    };
    addEventListener('input', () => { if (says.textContent !== 'Saving.') act.disabled = false; }); // new words can be saved, also in a form that was complete
    act.addEventListener('click', () => 'send' in main.dataset && location.hostname === '127.0.0.1' ? send() : save());
    // A page that SE shows is gone with its tab; the browser asks first while words are kept nowhere.
    if ('send' in main.dataset) addEventListener('beforeunload', (e) => { if (typed() !== kept) e.preventDefault(); });
    who.addEventListener('input', () => { who.setAttribute('value', who.value); says.textContent = ''; }); // the file holds what the page holds
    comment.addEventListener('input', () => { comment.textContent = comment.value; says.textContent = ''; });
    document.querySelector('.se-form').addEventListener('input', () => { says.textContent = ''; });
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
