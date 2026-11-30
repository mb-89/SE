// Runs in the page: opens one chapter, waits until its DOM is quiet and returns its measurements.
// It is one function expression, which look calls with {name, obs, index}.
async ({name, obs, index}) => {
    globalThis.__deckLook.chapter = name;
    const settle = () => new Promise(resolve => {
        let timer;
        const quiet = () => { observer.disconnect(); clearTimeout(limit); resolve(); };
        const observer = new MutationObserver(() => { clearTimeout(timer); timer = setTimeout(quiet, 150); });
        observer.observe(document, {subtree: true, childList: true, attributes: true, characterData: true});
        const limit = setTimeout(quiet, 3000);
        timer = setTimeout(quiet, 150);
    });
    let root;
    if (obs) {
        await Promise.resolve(globalThis.obsArtifact.activateChapter(name));
        root = document.querySelector(`[data-chapter="${CSS.escape(name)}"]`) || document.body;
    } else {
        const marked = [...document.querySelectorAll("[data-chapter]")];
        const found = marked.length ? marked : [...document.querySelectorAll("section")];
        root = found[index] || document.body;
        root.scrollIntoView({block: "start"});
    }
    await settle();
    await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));

    const describe = element => {
        let label = element.tagName.toLowerCase();
        if (element.id) label += `#${element.id}`;
        else if (typeof element.className === "string" && element.className.trim()) {
            label += `.${element.className.trim().split(/\s+/)[0]}`;
        }
        const text = (element.innerText || element.textContent || "").trim().replace(/\s+/g, " ");
        return text ? `${label} "${text.length > 40 ? `${text.slice(0, 40)}…` : text}"` : label;
    };
    const ownText = element => [...element.childNodes].some(node => node.nodeType === 3 && node.textContent.trim());
    const MEDIA = "img, svg, canvas, video, picture, iframe";
    const FIGURES = "figure, img, svg, canvas, video, [data-artifact-figure]";
    // What the reader can see of an element: its box cut to every ancestor that clips its overflow
    // (a collapsed section is a box of no height that clips its content away), or null.
    const shown = (element, clip) => {
        if (element.checkVisibility && !element.checkVisibility({checkVisibilityCSS: true})) return null;
        const box = element.getBoundingClientRect();
        const cut = {left: Math.max(box.left, clip.left), right: Math.min(box.right, clip.right),
                     top: Math.max(box.top, clip.top), bottom: Math.min(box.bottom, clip.bottom)};
        return cut.right - cut.left > 0 && cut.bottom - cut.top > 0 ? cut : null;
    };
    const visible = element => shown(element, EVERYWHERE) !== null;
    const EVERYWHERE = {left: -Infinity, right: Infinity, top: -Infinity, bottom: Infinity};

    const positions = new Map();
    const elements = [];
    // `scroller`: an ancestor handles sideways overflow itself (it scrolls or clips), so the page does not.
    const walk = (element, parent, scroller, clip) => {
        const style = getComputedStyle(element);
        if (style.display === "contents") {
            for (const child of element.children) walk(child, parent, scroller, clip);
            return;
        }
        const box = shown(element, clip);
        if (!box) return;
        const entry = {
            name: describe(element), parent, scroller, ...box,
            clip_x: /hidden|clip/.test(style.overflowX), clip_y: /hidden|clip/.test(style.overflowY),
            scroll_width: element.scrollWidth, client_width: element.clientWidth,
            scroll_height: element.scrollHeight, client_height: element.clientHeight,
            text: ownText(element),
        };
        positions.set(element, elements.length);
        elements.push(entry);
        const own = element.getBoundingClientRect();
        const clipsX = style.overflowX !== "visible";
        const clipsY = style.overflowY !== "visible";
        const inner = {
            left: clipsX ? Math.max(clip.left, own.left) : clip.left, right: clipsX ? Math.min(clip.right, own.right) : clip.right,
            top: clipsY ? Math.max(clip.top, own.top) : clip.top, bottom: clipsY ? Math.min(clip.bottom, own.bottom) : clip.bottom,
        };
        for (const child of element.children) walk(child, positions.get(element), scroller || clipsX, inner);
    };
    walk(root, -1, false, EVERYWHERE);

    // The outermost figures the reader is shown: rendered, inside what the walk saw (a figure of no
    // size is one of the findings, so its own size does not hide it).
    const outer = [...root.querySelectorAll(FIGURES)].filter(figure => !figure.parentElement.closest(FIGURES)
        && figure.getClientRects().length && positions.has(figure.parentElement));
    const figures = outer.map(figure => {
        const box = figure.getBoundingClientRect();
        const media = [figure, ...figure.querySelectorAll(MEDIA)].filter(item => item.matches(MEDIA) && visible(item));
        return {
            name: describe(figure), width: box.width, height: box.height,
            text: (figure.innerText || "").trim().length, media: media.length,
            broken: media.some(item => item.tagName === "IMG" && (!item.complete || item.naturalWidth === 0)),
        };
    });
    return {
        name, text: (root.innerText || "").trim().length,
        media: [...root.querySelectorAll(MEDIA)].filter(visible).length,
        height: root.getBoundingClientRect().height, elements, figures,
        scroll_width: document.documentElement.scrollWidth,
    };
}
