// The page of decisions (PG4): a press sends the answers, the panel says what SE will do, and Confirm sends the key.
(() => {
  const start = () => {
    const main = document.querySelector('main'), says = document.getElementById('se-says'), panel = document.getElementById('se-panel');
    const buttons = [...document.querySelectorAll('[data-se-action]')];
    const say = (text, bad) => { says.textContent = text; says.className = bad ? 'bad' : ''; };
    for (const t of document.querySelectorAll('time')) {
      const at = new Date(t.dateTime);
      t.textContent = at.toLocaleString('en-GB', {day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit'});
    }
    for (const g of document.querySelectorAll('.choices')) if (!g.querySelector(':checked')) g.querySelector('input').checked = true;
    if (main.dataset.mode !== 'send') return;

    const text = card => card.querySelector('textarea')?.value.trim() || '';
    const answer = card => {
      const on = card.querySelector('.choices :checked');
      return {id: card.dataset.id, version: card.dataset.version, act: on ? on.dataset.act : 'bless', option: on ? on.dataset.option : '', text: text(card)};
    };
    const cards = [...document.querySelectorAll('.card')];
    const chosen = () => cards.filter(c => c.querySelector('.choices')).map(answer).filter(a => a.act || a.text);
    const count = () => { const n = chosen().length; say(n === 0 ? 'Nothing chosen yet.' : n === 1 ? '1 answer to send.' : n + ' answers to send.'); };
    for (const c of cards) {
      const label = c.querySelector('.text > span'), was = label?.textContent;
      c.addEventListener('input', () => {
        if (label) label.textContent = {ask: 'Your question', decline: 'Why not'}[c.querySelector('.choices :checked')?.dataset.act] || was;
        if (c.querySelector('.choices')) count();
      });
    }

    const post = async (verb, body) => {
      const got = await fetch(location.pathname + '/' + verb + location.search, {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(body)});
      if (!got.ok) throw new Error(got.status);
      return got.json();
    };
    const busy = is => { for (const b of buttons) b.disabled = is; };
    const lost = () => { busy(false); say('SE does not answer. Open the page again: se open ' + main.dataset.page, true); };
    const mark = refused => {
      for (const c of cards) c.querySelector('.refused')?.remove();
      let first;
      for (const r of refused || []) {
        const c = cards.find(x => x.dataset.id === r.id);
        if (!c) continue;
        const d = document.createElement('div');
        d.className = 'refused';
        d.setAttribute('role', 'alert');
        for (const t of r.lines) { const p = document.createElement('p'); p.textContent = t; d.append(p); }
        c.append(d);
        first ??= c;
      }
      first?.scrollIntoView({block: 'center'});
    };
    const confirm = async key => {
      say('SE works on it …');
      try {
        const got = await post('confirm', {key});
        if (!got.page) { busy(false); say(got.says, true); return; }
        delete window.SEDictate; // the window stays, and the new page needs its microphones
        document.open();
        document.write(got.page);
        document.close();
      } catch (e) { lost(); }
    };
    const press = async answers => {
      busy(true);
      try {
        const got = await post('arm', {item: main.dataset.item, answers});
        mark(got.refused);
        if (!got.key) { busy(false); say(got.says, true); return; }
        if (got.direct) { confirm(got.key); return; }
        const list = panel.querySelector('ul');
        list.replaceChildren(...got.lines.map(t => Object.assign(document.createElement('li'), {textContent: t})));
        panel.returnValue = '';
        panel.showModal();
        panel.onclose = () => {
          if (panel.returnValue === 'yes') confirm(got.key);
          else { busy(false); say('Nothing sent.'); }
        };
      } catch (e) { lost(); }
    };
    document.getElementById('se-yes').addEventListener('click', () => panel.close('yes'));
    document.getElementById('se-no').addEventListener('click', () => panel.close(''));
    document.getElementById('se-act')?.addEventListener('click', () => {
      const a = chosen();
      if (a.length) press(a); else say('Nothing chosen yet.', true);
    });
    for (const c of cards) c.querySelector('.one')?.addEventListener('click', () => press([answer(c)]));
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
