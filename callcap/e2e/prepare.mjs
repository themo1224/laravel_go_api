import { spawnSync } from 'node:child_process';
import { mkdirSync, writeFileSync } from 'node:fs';

function run(args, extraEnv = {}) {
    const result = spawnSync('go', args, {
        encoding: 'utf8',
        env: { ...process.env, ...extraEnv },
        shell: false,
    });
    if (result.status !== 0) {
        process.stderr.write(result.stdout ?? '');
        process.stderr.write(result.stderr ?? '');
        process.exit(result.status ?? 1);
    }
    return `${result.stdout ?? ''}${result.stderr ?? ''}`;
}

run(['run', '.', 'migrate:fresh', '--force']);
const output = run(['run', '.', 'db:seed', 'demo'], { CALLCAP_SEED_DEMO: '1' });
const tokens = {};
for (const line of output.split(/\r?\n/)) {
    const match = line.match(/^(north|south|admin|reader):\s+(\S+)$/);
    if (match) {
        tokens[match[1]] = match[2];
    }
}
if (!tokens.admin || !tokens.reader || !tokens.south) {
    process.stderr.write(output);
    throw new Error('demo seed did not print operator and worker tokens');
}
mkdirSync('e2e', { recursive: true });
writeFileSync('e2e/.tokens.json', JSON.stringify(tokens));
