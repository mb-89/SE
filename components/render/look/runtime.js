// Runs in the page before any of its scripts: the stand-in runtime and the request log. It is one
// function expression, which look calls with the declared capabilities.
declared => {
    const log = globalThis.__deckLook = {requests: [], chapter: "page"};
    const namespace = new Proxy({}, {get: () => async () => ({})});
    globalThis.claude = {
        use: async name => {
            log.requests.push({capability: String(name), chapter: log.chapter});
            if (declared.includes(name)) return namespace;
            throw Object.assign(new Error("not_granted"), {code: "not_granted"});
        },
    };
}
