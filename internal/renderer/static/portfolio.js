(() => {
    const theme = document.getElementById('theme');
    const root = document.documentElement;
    const menu = document.getElementById('menu');
    const links = document.getElementById('nav-links');
    root.classList.add('enhanced');
    theme.setAttribute('aria-pressed', root.classList.contains('dark'));
    theme.onclick = () => {
        const dark = root.classList.toggle('dark');
        theme.setAttribute('aria-pressed', dark);
        try { localStorage.setItem('theme', dark ? 'dark' : 'light'); } catch {}
    };

    for (const link of links.children) {
        if (location.pathname.startsWith(link.pathname)) {
            link.setAttribute('aria-current', location.pathname === link.pathname ? 'page' : 'location');
        }
    }

    function expand(open) {
        menu.setAttribute('aria-expanded', open);
        links.classList.toggle('expanded', open);
    }
    menu.onclick = () => {
        const open = menu.getAttribute('aria-expanded') !== 'true';
        expand(open);
        if (open) links.querySelector('a').focus();
    };
    document.addEventListener('keydown', event => {
        if (event.key === 'Escape' && links.classList.contains('expanded')) {
            expand(false);
            menu.focus();
        }
    });

    const clock = document.getElementById('clock');
    if (clock) {
        const localTime = new Intl.DateTimeFormat('en-GB', {
            hour: '2-digit', minute: '2-digit', timeZone: 'Asia/Ho_Chi_Minh',
        });
        const tick = () => clock.textContent = localTime.format(new Date());
        tick();
        setInterval(tick, 10000);
    }

    const filters = document.querySelector('.project-tools');
    if (!filters) return;
    const input = document.getElementById('find');
    const buttons = [...filters.querySelectorAll('button')];
    const cards = [...document.querySelectorAll('.project-card')];
    const params = new URLSearchParams(location.search);
    let category = buttons.find(b => b.value === params.get('category'))?.value || '';
    input.value = params.get('q') || '';
    filters.hidden = input.hidden = false;

    function render() {
        const query = input.value.trim().toLowerCase().split(/\s+/);
        for (const button of buttons) {
            button.setAttribute('aria-pressed', category === button.value);
        }
        let count = 0;
        for (const card of cards) {
            const match = !category || (category === 'live'
                ? card.hasAttribute('data-live') : category === card.dataset.category);
            const text = (card.textContent + ' ' + card.dataset.stack).toLowerCase();
            card.hidden = !match || !query.every(word => text.includes(word));
            if (!card.hidden) count++;
        }
        document.getElementById('result-count').textContent = count + (count === 1 ? ' project' : ' projects');
        document.querySelector('.empty-projects').hidden = count !== 0;
    }

    function update() {
        const url = new URL(location.href);
        for (const [key, value] of [['q', input.value.trim()], ['category', category]]) {
            if (value) url.searchParams.set(key, value);
            else url.searchParams.delete(key);
        }
        history.replaceState(null, '', url);
        render();
    }

    for (const button of buttons) {
        button.onclick = () => { category = button.value; update(); };
    }
    input.oninput = update;
    document.getElementById('clear').onclick = () => {
        input.value = category = '';
        update();
        input.focus();
    };
    render();
})();
