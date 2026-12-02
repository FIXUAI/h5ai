import './styles.css';
type Entry = { name: string; path: string; isDir: boolean; size: number; modified: string };
type Listing = { path: string; entries: Entry[]; total: number; offset: number; limit: number; title: string };
const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;
const paths = {
 menu: 'M4 6h16M4 12h16M4 18h16', refresh: 'M20 7v5h-5M4 17v-5h5M19 12a7 7 0 0 0-12-5L4 10m16 4-3 3a7 7 0 0 1-12-5',
 grid: 'M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z', list: 'M8 6h12M8 12h12M8 18h12M4 6h.1M4 12h.1M4 18h.1',
 search: 'm20 20-5-5M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0', home: 'm3 10 9-7 9 7M5 9v12h5v-7h4v7h5V9',
 folder: 'M3 6h7l2 2h9v12H3zM3 6V4h6l2 2', file: 'M5 3h9l5 5v13H5zM14 3v6h5',
 download: 'M12 3v12m-5-5 5 5 5-5M4 16v5h16v-5', eye: 'M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12m13 0a3 3 0 1 1-6 0 3 3 0 0 1 6 0', chevron: 'm9 5 7 7-7 7'
};
function icon(name: keyof typeof paths) {
 const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
 svg.setAttribute('viewBox', '0 0 24 24'); svg.setAttribute('fill', 'none'); svg.setAttribute('stroke', 'currentColor'); svg.setAttribute('stroke-width', '1.6'); svg.setAttribute('aria-hidden', 'true');
 const shape = document.createElementNS(svg.namespaceURI, 'path'); shape.setAttribute('d', paths[name]); svg.append(shape); return svg;
}
function text(tag: string, value: string, cls = '') { const element = document.createElement(tag); element.textContent = value; element.className = cls; return element; }
const urlFor = (p: string) => p.split('/').map(encodeURIComponent).join('/');
const size = (n: number) => { if (n < 1024) return `${n} B`; const units = ['KiB', 'MiB', 'GiB', 'TiB']; let i = -1; do { n /= 1024; i++; } while (n >= 1024 && i < 3); return `${n.toFixed(n < 10 ? 1 : 0)} ${units[i]}`; };
const date = (v: string) => new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(v));
const previewable = /\.(png|jpe?g|gif|webp|avif|mp3|ogg|wav|mp4|webm|txt|md|csv|json|log|ya?ml|go|py|js|ts|css)$/i;
let current = '/'; try { current = decodeURIComponent(location.pathname); } catch { /* root fallback */ }
let sort = 'name', order = 'asc', offset = 0, query = '', grid = false;
let request: AbortController | undefined, last: Listing | undefined;
$('sidebar-toggle').append(icon('menu')); $('refresh').append(icon('refresh')); $('view-toggle').append(icon('grid')); $('search-icon').append(icon('search')); $('home-icon').append(icon('home'));
async function api(p: string, signal?: AbortSignal, params: Record<string, string> = {}) {
 const url = new URL('/api/v1/list', location.origin); url.search = new URLSearchParams({ path: p, ...params }).toString();
 const response = await fetch(url, { signal, cache: 'no-store' });
 if (!response.ok) throw new Error(response.status === 404 ? '目录不存在或无法访问。' : response.status === 422 ? '这个目录的文件数超过了配置限制，请拆分目录。' : '暂时无法读取目录，请稍后重试。');
 return await response.json() as Listing;
}
function breadcrumbs() {
 const nav = $('breadcrumbs'); nav.replaceChildren(); const root = document.createElement('a'); root.href = '/'; root.append(icon('home')); root.setAttribute('aria-label', '首页'); root.onclick = e => { e.preventDefault(); navigate('/'); }; nav.append(root);
 let p = ''; for (const part of current.split('/').filter(Boolean)) { p += `/${part}`; const target = p + '/'; nav.append(text('span', '/', 'crumb-divider')); const a = document.createElement('a'); a.textContent = part; a.href = urlFor(target); a.onclick = e => { e.preventDefault(); navigate(target); }; nav.append(a); }
}
function navigate(p: string, push = true) {
 current = p.endsWith('/') ? p : p + '/'; offset = 0; query = ''; $<HTMLInputElement>('search').value = '';
 if (push) history.pushState({}, '', urlFor(current)); breadcrumbs(); void load();
 if (matchMedia('(max-width: 760px)').matches) { document.body.classList.remove('sidebar-open'); $('sidebar-toggle').setAttribute('aria-expanded', 'false'); }
}
function fileLink(e: Entry) {
 const a = document.createElement('a'); a.href = urlFor(e.isDir ? e.path.replace(/\/$/, '') + '/' : e.path); a.className = 'file-name';
 const glyph = document.createElement('span'); glyph.className = e.isDir ? 'file-icon folder' : 'file-icon document'; glyph.append(icon(e.isDir ? 'folder' : 'file')); a.append(glyph, text('span', e.name));
 if (e.isDir) a.onclick = ev => { ev.preventDefault(); navigate(e.path); }; else a.download = e.name; return a;
}
function actions(e: Entry) {
 const span = document.createElement('span'); span.className = 'file-actions'; if (e.isDir) return span;
 if (previewable.test(e.name)) { const b = document.createElement('button'); b.className = 'icon-button'; b.setAttribute('aria-label', `预览 ${e.name}`); b.title = '预览'; b.append(icon('eye')); b.onclick = () => void preview(e); span.append(b); }
 const a = document.createElement('a'); a.className = 'icon-button'; a.href = urlFor(e.path); a.download = e.name; a.setAttribute('aria-label', `下载 ${e.name}`); a.title = '下载'; a.append(icon('download')); span.append(a); return span;
}
function render(data: Listing) {
 last = data; const tbody = $('files'), cards = $('grid'); tbody.replaceChildren(); cards.replaceChildren();
 if (current !== '/') { const row = document.createElement('tr'), td = document.createElement('td'); td.colSpan = 4; const a = fileLink({ name: '..', path: current.replace(/[^/]+\/$/, '').replace(/\/$/,'') || '/', isDir: true, size: 0, modified: '' }); a.classList.add('parent'); td.append(a); row.append(td); tbody.append(row); }
 for (const e of data.entries) {
  const tr = document.createElement('tr'), name = document.createElement('td'), act = document.createElement('td'); name.append(fileLink(e)); act.append(actions(e)); tr.append(name, text('td', date(e.modified), 'modified'), text('td', e.isDir ? '—' : size(e.size), 'size'), act); tbody.append(tr);
  const card = document.createElement('article'); card.className = 'file-card'; card.append(fileLink(e), text('span', e.isDir ? '文件夹' : size(e.size), 'card-meta'), actions(e)); cards.append(card);
 }
 $('message').textContent = data.total === 0 ? (query ? '没有匹配的文件。' : '这个文件夹是空的。') : '';
 $('status').textContent = `${data.total.toLocaleString()} ${query ? '个匹配项目' : '个项目'}`;
 $('page-info').textContent = `${Math.floor(data.offset / data.limit) + 1} / ${Math.max(1, Math.ceil(data.total / data.limit))}`;
 $<HTMLButtonElement>('prev').disabled = data.offset === 0; $<HTMLButtonElement>('next').disabled = data.offset + data.limit >= data.total; $('pagination').hidden = data.total <= data.limit;
 $('site-title').textContent = data.title; document.title = `${current === '/' ? data.title : current.split('/').filter(Boolean).at(-1)} · h5ai`;
 for (const b of document.querySelectorAll<HTMLButtonElement>('[data-sort]')) { b.textContent = ({ name: '名称', modified: '修改时间', size: '大小' } as Record<string, string>)[b.dataset.sort!] + (b.dataset.sort === sort ? (order === 'asc' ? ' ↑' : ' ↓') : ''); }
}
async function load() {
 request?.abort(); request = new AbortController(); const active = request; $('message').textContent = '正在读取目录…'; $('content').setAttribute('aria-busy', 'true');
 try { const data = await api(current, active.signal, { sort, order, offset: String(offset), limit: '200', q: query }); if (request === active) render(data); }
 catch (error) { if (!active.signal.aborted) { last = undefined; $('pagination').hidden = true; $('files').replaceChildren(); $('grid').replaceChildren(); $('message').textContent = error instanceof Error ? error.message : '加载失败'; $('status').textContent = '读取失败'; } }
 finally { if (request === active) $('content').setAttribute('aria-busy', 'false'); }
}
async function tree(target: HTMLElement, p: string) {
 target.replaceChildren(text('span', '读取中…', 'tree-loading'));
 try {
  const data = await api(p, undefined, { limit: '500' }); target.replaceChildren();
  for (const e of data.entries.filter(e => e.isDir)) {
   const item = document.createElement('div'), row = document.createElement('div'), expand = document.createElement('button'), children = document.createElement('div'); row.className = 'tree-row'; expand.className = 'tree-expand'; expand.append(icon('chevron')); expand.setAttribute('aria-label', `展开 ${e.name}`); expand.setAttribute('aria-expanded', 'false');
   const a = document.createElement('a'); a.href = urlFor(e.path + '/'); a.append(icon('folder'), text('span', e.name)); a.onclick = ev => { ev.preventDefault(); navigate(e.path); };
   children.className = 'tree-children'; children.hidden = true; expand.onclick = () => { const opened = children.hidden; children.hidden = !opened; expand.setAttribute('aria-expanded', String(opened)); if (opened && !children.childElementCount) void tree(children, e.path + '/'); };
   row.append(expand, a); item.append(row, children); target.append(item);
  }
  if (data.total > 500) target.append(text('div', '其余项目请在右侧查看', 'tree-loading')); else if (!target.childElementCount) target.append(text('div', '没有子文件夹', 'tree-loading'));
 } catch { target.replaceChildren(text('span', '目录树暂不可用', 'tree-loading')); }
}
let previewRequest: AbortController | undefined;
async function preview(e: Entry) {
 const dialog = $<HTMLDialogElement>('preview-dialog'), container = $('preview-content'); previewRequest?.abort(); previewRequest = new AbortController(); const active = previewRequest;
 $('preview-name').textContent = e.name; container.replaceChildren(); const a = $<HTMLAnchorElement>('preview-download'); a.href = urlFor(e.path); a.download = e.name;
 dialog.showModal(); const url = '/api/v1/preview?' + new URLSearchParams({ path: e.path });
 if (/\.(png|jpe?g|gif|webp|avif)$/i.test(e.name)) { const image = new Image(); image.alt = e.name; image.src = url; image.onerror = () => container.replaceChildren(text('p', '图片暂时无法预览，请下载查看。')); container.append(image); }
 else if (/\.(mp3|ogg|wav|mp4|webm)$/i.test(e.name)) { const media = document.createElement(/\.(mp4|webm)$/i.test(e.name) ? 'video' : 'audio'); media.controls = true; media.preload = 'metadata'; media.src = url; container.append(media); }
 else { container.append(text('p', '正在加载预览…')); try { const response = await fetch(url, { signal: active.signal, cache: 'no-store' }); if (!response.ok) throw new Error('无法预览这个文件（文本预览上限为 256 KiB），请下载查看。'); const body = await response.text(); if (!active.signal.aborted) container.replaceChildren(text('pre', body)); } catch (error) { if (!active.signal.aborted) container.replaceChildren(text('p', error instanceof Error ? error.message : '预览失败')); } }
}
$('preview-close').onclick = () => $<HTMLDialogElement>('preview-dialog').close();
$('preview-dialog').addEventListener('close', () => { previewRequest?.abort(); $('preview-content').replaceChildren(); });
$('sidebar-toggle').onclick = () => { const opened = document.body.classList.toggle('sidebar-open'); if (!matchMedia('(max-width: 760px)').matches) document.body.classList.toggle('sidebar-hidden'); $('sidebar-toggle').setAttribute('aria-expanded', String(matchMedia('(max-width: 760px)').matches ? opened : !document.body.classList.contains('sidebar-hidden'))); };
$('refresh').onclick = () => { void load(); void tree($('tree'), '/'); };
$('view-toggle').onclick = () => { grid = !grid; $('grid').hidden = !grid; $('file-table').hidden = grid; $('view-toggle').replaceChildren(icon(grid ? 'list' : 'grid')); $('view-toggle').setAttribute('aria-pressed', String(grid)); $('view-toggle').setAttribute('aria-label', grid ? '切换列表视图' : '切换网格视图'); if (last) render(last); };
let timer: ReturnType<typeof setTimeout>;
$('search').addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(() => { query = $<HTMLInputElement>('search').value; offset = 0; void load(); }, 250); });
for (const b of document.querySelectorAll<HTMLButtonElement>('[data-sort]')) b.onclick = () => { const value = b.dataset.sort!; order = sort === value && order === 'asc' ? 'desc' : 'asc'; sort = value; offset = 0; void load(); };
$('prev').onclick = () => { offset = Math.max(0, offset - 200); void load(); }; $('next').onclick = () => { offset += 200; void load(); };
$('site-home').onclick = e => { e.preventDefault(); navigate('/'); };
window.addEventListener('popstate', () => { try { current = decodeURIComponent(location.pathname); navigate(current, false); } catch { $('message').textContent = '无效的目录路径。'; } });
breadcrumbs(); void load(); void tree($('tree'), '/');
