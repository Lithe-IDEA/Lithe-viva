import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import test from 'node:test';

// A plain YAML scalar cannot contain ": " without being quoted, which is how
// one sentence with a colon used to break the whole Astro build.
test('content front matter keeps colons quoted', () => {
  for (const locale of ['en', 'zh']) {
    const directory = join(process.cwd(), 'content', locale);
    for (const file of readdirSync(directory).filter(name => name.endsWith('.md'))) {
      const text = readFileSync(join(directory, file), 'utf8');
      const frontMatter = /^---\n([\s\S]*?)\n---\n/.exec(text)?.[1] ?? '';
      for (const line of frontMatter.split('\n')) {
        const match = /^(title|description): (.*)$/.exec(line);
        if (!match) continue;
        const value = match[2];
        if (value.includes(': ') && !value.startsWith('"') && !value.startsWith("'")) {
          assert.fail(`${locale}/${file}: ${match[1]} needs quotes: ${value}`);
        }
      }
    }
  }
});
