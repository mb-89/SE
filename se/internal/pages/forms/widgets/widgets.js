// The form of an SE document (PG2.1). It walks its widgets to give the document as edited, and checks nothing: what is
// no number stays text, so that the write gate can name it.
(() => {
  const start = () => {
    const form = document.querySelector('.se-form'), block = document.getElementById('se-answers');
    const controls = 'input,textarea,select';
    const stored = (el) => ('v' in el.dataset ? JSON.parse(el.dataset.v) : undefined);

    const single = (el) => {
      if (!('e' in el.dataset)) return stored(el);
      const kind = el.dataset.k;
      if (kind === 'choice' || kind === 'yesno') {
        const c = el.querySelector('input:checked,select');
        return c && c.value ? JSON.parse(c.value) : undefined;
      }
      const text = el.querySelector(controls).value;
      if (kind === 'text') return text === '' ? undefined : text;
      const t = text.trim(), n = Number(t);
      if (t === '') return undefined;
      return /^[-+]?\d+(\.\d+)?$/.test(t) && (t.includes('.') || Number.isSafeInteger(n)) ? n : text;
    };
    // A list that the template requires and that may be empty is [] once somebody worked on the form: else nobody could
    // finish the document. It brings no group to life that has nothing else.
    let touched = 'touched' in form.dataset;
    const fields = (el) => {
      const all = [...el.children].filter((w) => 'n' in w.dataset).map((w) => [w, value(w)]);
      const some = el === form || el.classList.contains('item') || all.some((p) => p[1] !== undefined);
      const pairs = all.map(([w, v]) => [w.dataset.n, v ?? (touched && some && 'empty' in w.dataset ? [] : undefined)]).filter((p) => p[1] !== undefined);
      return pairs.length ? Object.fromEntries(pairs) : stored(el);
    };
    const value = (el) => {
      switch (el.dataset.k) {
        case 'none': case 'gone': return stored(el);
        case 'group': return fields(el);
        case 'list': case 'objects': {
          const rows = [...el.querySelector('.list').children].map((x) => (x.classList.contains('item') ? value(x) ?? {} : value(x)));
          const kept = rows.filter((v) => v !== undefined);
          return kept.length ? kept : stored(el);
        }
        default: return single(el);
      }
    };
    const read = () => fields(form) ?? {};

    // A saved copy holds only what the HTML says, so the state of each control goes into its attributes. A text area
    // drops its first line break when the copy opens: it gets one more.
    const keep = (c) => {
      if (c.type === 'radio') c.toggleAttribute('checked', c.checked);
      else if (c.tagName === 'SELECT') for (const o of c.options) o.toggleAttribute('selected', o.selected);
      else if (c.tagName === 'TEXTAREA') { const v = c.value; c.value = v; c.textContent = '\n' + v; }
      else c.setAttribute('value', c.value);
    };
    const write = () => { touched = true; form.dataset.touched = ''; block.textContent = JSON.stringify(read()).replace(/</g, '\\u003c'); };

    let last = 0;
    const add = (w) => {
      const item = w.querySelector(':scope > template').content.cloneNode(true).firstElementChild;
      const names = {};
      for (const r of item.querySelectorAll('input[type=radio]')) {
        if (!names[r.name]) {
          do last++; while (form.querySelector(`[name="a${last}"]`));
          names[r.name] = 'a' + last;
        }
        r.name = names[r.name];
      }
      w.querySelector(':scope > .list').append(item);
      item.querySelector(controls + ',button').focus();
    };

    form.querySelectorAll('textarea').forEach(keep);
    form.addEventListener('input', (ev) => {
      const c = ev.target, el = c.closest('.entry,.w');
      if (!el) return;
      el.dataset.e = '';
      (c.type === 'radio' ? el.querySelectorAll('input') : [c]).forEach(keep);
      write();
    });
    form.addEventListener('click', (ev) => {
      const b = ev.target.closest('[data-act]');
      if (!b) return;
      const w = b.closest('.w');
      if (b.dataset.act === 'add') add(w);
      if (b.dataset.act === 'gone') w.remove();
      if (b.dataset.act === 'drop') {
        b.closest('.entry,.item').remove();
        w.querySelector(':scope > .btn').focus();
      }
      write();
    });
    window.SEForm = {read};
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
