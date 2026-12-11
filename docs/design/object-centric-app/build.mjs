import { readFileSync, writeFileSync } from 'node:fs';
import vm from 'node:vm';

const here = new URL('.', import.meta.url);
const read = (p) => readFileSync(new URL(p, here), 'utf8');
const core = read('src/core.js');
const app = read('src/app.js');
const catalog = readFileSync(process.argv[2] || new URL('sample-catalog.json', here), 'utf8');
vm.runInThisContext(core);
const idx = Lineage.buildIndex(JSON.parse(catalog));
const slots = {
  '/*CSS*/': read('src/styles.css'),
  '/*SIDEBAR*/': Lineage.sidebar(idx),
  '/*MAIN*/': Lineage.views.overview(idx).html,
  '/*DATA*/': JSON.stringify(JSON.parse(catalog)).replace(/</g, '\\u003c'),
  '/*CORE*/': core,
  '/*APP*/': app,
};
let out = read('src/page.html');
for (const [slot, value] of Object.entries(slots)) out = out.replace(slot, () => (value));
out = out.replace('<title>Lineage</title>', () => `<title>Lineage · ${idx.service.name}</title>`);
writeFileSync(new URL('index.html', here), out);
console.log(`index.html written: ${(out.length / 1024).toFixed(0)} KB, ${idx.objects.length} objects, ${idx.queries.length} queries, ${idx.events.length} events, ${idx.commands.length} commands`);
