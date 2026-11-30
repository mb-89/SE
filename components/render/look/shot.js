// Runs in the page: the box of the chapter at index, in the document's coordinates, for its
// screenshot, or null where the page has no such chapter. It is one function expression.
index => {
    const marked = [...document.querySelectorAll("[data-chapter]")];
    const found = marked.length ? marked : [...document.querySelectorAll("section")];
    const root = found[index];
    if (!root) return null;
    root.scrollIntoView({block: "start"});
    const box = root.getBoundingClientRect();
    return {x: box.left + scrollX, y: box.top + scrollY, width: box.width, height: box.height};
}
