import { readFileSync } from "node:fs";
import vm from "node:vm";
import assert from "node:assert/strict";

const here = new URL(".", import.meta.url);
const core = readFileSync(new URL("src/core.js", here), "utf8");
const html = readFileSync(new URL("index.html", here), "utf8");
const catalog = JSON.parse(readFileSync(new URL("sample-catalog.json", here), "utf8"));
const dom = new vm.createContext({ CSS: { escape: (s) => s } });
vm.runInContext(core, dom);
const { Lineage } = dom;
const idx = Lineage.buildIndex(catalog);
const msgs = idx.service.commands.concat(idx.service.events, idx.service.queries);
assert.equal(idx.commands.length + idx.events.length + idx.queries.length, msgs.length);
assert.equal(idx.objects.length, catalog.dataProducts.filter((p) => !p.hidden).length);
for (const m of msgs)
	for (const r of m.triggers || [])
		assert.ok(idx.byId.has(r.id), `dangling trigger ${m.id} -> ${r.id}`);
for (const o of idx.objects)
	for (const e of o.feeds) assert.ok(idx.evtOf.get(e).feeds.includes(o.id));
for (const e of idx.events)
	for (const o of e.feeds) assert.ok(idx.objOf.get(o).feeds.includes(e.id));
for (const q of idx.queries)
	if (q.linked) assert.ok(idx.objOf.get(q.object).queries.includes(q.id));
assert.ok(
	idx.domains.every((d) => d.color && d.objects.length + d.events.length + d.commands.length >= 0),
);
assert.ok(Lineage.signals(idx).length >= 5);

const routes = [
	"",
	"signals",
	"objects",
	"queries",
	"events",
	"commands",
	"missing/x",
	...idx.domains.map((d) => `domain/${d.id}`),
	...idx.objects.map((o) => `object/${o.id}`),
	...idx.queries.map((q) => `query/${q.id}`),
	...idx.commands.map((c) => `command/${c.id}`),
	...idx.events.map((e) => `event/${e.id}`),
];
const known = new Set(
	idx.all
		.map((m) => m.id)
		.concat(
			idx.objects.map((o) => o.id),
			idx.domains.map((d) => d.id),
		),
);
let graphs = 0;
for (const r of routes) {
	const view = Lineage.views.resolve(idx, r);
	assert.ok(view.html.includes('<h1 tabindex="-1"'), `h1 in ${r}`);
	for (const m of view.html.matchAll(/href="#\/([a-z]+)\/([^"]+)"/g))
		assert.ok(known.has(m[2]), `dead link ${m[0]} in ${r}`);
	for (const m of view.html.matchAll(/<svg[^>]*viewBox="0 0 (\d+) (\d+)"/g)) {
		assert.ok(+m[1] > 0 && +m[2] > 0);
		graphs++;
	}
}
const shipped = ["#/domain/", "#/object/", "#/signals"].every((p) => html.includes(`href="${p}`));
assert.ok(shipped && html.includes('id="catalog-data"'), "index.html is built");
console.log(
	`ok: ${msgs.length} messages, ${idx.objects.length} objects, ${idx.domains.length} domains, ${Lineage.signals(idx).length} findings, ${routes.length} routes, ${graphs} graphs`,
);
