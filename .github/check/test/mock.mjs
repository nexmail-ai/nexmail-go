// A stand-in for the nexmail API that remembers every request. GET /_log returns them.
import { createServer } from 'node:http';
const brands = Array.from({ length: 120 }, (_, i) => ({ id: `b${i}`, name: `Brand ${i}`, website: null, logoUrl: null, plan: null, createdAt: '2026-01-01T00:00:00Z', updatedAt: '2026-01-01T00:00:00Z' }));
import { createHmac } from 'node:crypto';
const hook = '{"id":"e1","type":"message.sent","createdAt":"2026-01-01T00:00:00Z","organizationId":"o","clientId":null,"data":{"to":"Zoë ☕"}}';
const sign = t => `t=${t},v1=${createHmac('sha256', 'whsec_test').update(`${t}.${hook}`).digest('hex')}`;
const log = []; const tries = {};
createServer((req, res) => {
  let body = ''; req.on('data', d => (body += d)).on('end', () => {
    const url = new URL(req.url, 'http://x'); const run = req.headers['x-run'] ?? '';
    const send = (code, json) => { res.writeHead(code, { 'content-type': 'application/json' }); res.end(JSON.stringify(json)); };
    if (url.pathname === '/_log') return send(200, log.filter(l => l.run === url.searchParams.get('run')));
    if (url.pathname === '/_webhook') { const t = Math.floor(Date.now() / 1000); return send(200, { body: hook, good: sign(t), old: sign(t - 1000) }); }
    log.push({ run, method: req.method, path: url.pathname, query: url.search, key: req.headers['idempotency-key'], auth: req.headers.authorization, body });
    if (req.headers.authorization !== 'Bearer nxm_test') return send(401, { message: 'bad key' });
    const p = url.pathname.replace('/api/v1/public', '');
    if (p === '/brands') {
      const o = +(url.searchParams.get('offset') ?? 0), l = +(url.searchParams.get('limit') ?? 50);
      return send(200, { data: brands.slice(o, o + l), total: 120, hasMore: o + l < 120 });
    }
    if (p === '/brands/ok/messages') return send(202, { data: { id: 's1', messages: [] } });
    if (p === '/brands/down/messages') return send(503, { message: 'down' });
    if (p === '/brands/flaky') { const k = run + p; tries[k] = (tries[k] ?? 0) + 1; return tries[k] === 1 ? send(503, {}) : send(200, { data: brands[0] }); }
    send(404, { message: 'No such brand' });
  });
}).listen(+process.env.PORT || 4899, () => console.log('ready'));
