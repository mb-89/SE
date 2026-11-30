// Runs in the page: the chapters to visit, each {name, obs}. It is one function expression.
() => {
    const artifact = globalThis.obsArtifact;
    if (typeof artifact?.navigationChapters === "function" && typeof artifact.activateChapter === "function") {
        return artifact.navigationChapters().map(chapter => ({name: chapter.slug, obs: true}));
    }
    const marked = [...document.querySelectorAll("[data-chapter]")];
    const found = marked.length ? marked : [...document.querySelectorAll("section")];
    if (!found.length) return [{name: "page", obs: false}];
    return found.map((element, index) => ({
        name: element.dataset.chapter || element.id || `section ${index + 1}`, obs: false,
    }));
}
