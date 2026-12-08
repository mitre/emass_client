// Tests for the diagram rules in scripts/diagrams.mjs. Run with `npm test`.
import assert from 'node:assert/strict';
import { mkdtempSync, mkdirSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { findSources, imagePathFor, sourcesChangedWithoutImage, sourcesMissingImage } from './diagrams.mjs';

function repoWith(files) {
  const root = mkdtempSync(join(tmpdir(), 'diagrams-'));
  for (const file of files) {
    mkdirSync(join(root, file, '..'), { recursive: true });
    writeFileSync(join(root, file), '');
  }
  return root;
}

test('a diagram source renders to an image of the same name beside it', () => {
  assert.equal(imagePathFor('images/architecture.d2'), 'images/architecture.svg');
  assert.equal(imagePathFor('images/nested/flow.d2'), 'images/nested/flow.svg');
});

test('every .d2 file under the diagram directories is found, sorted, and nothing else', () => {
  const root = repoWith([
    'images/b.d2',
    'images/a.d2',
    'images/a.svg',
    'images/photo.jpg',
    'images/nested/c.d2',
    'src/ignored.d2',
  ]);
  assert.deepEqual(findSources(root, ['images']), ['images/a.d2', 'images/b.d2', 'images/nested/c.d2']);
});

test('a diagram directory that does not exist yields no sources', () => {
  assert.deepEqual(findSources(repoWith(['README.md']), ['images']), []);
});

test('a source with no rendered image beside it is reported', () => {
  const root = repoWith(['images/a.d2', 'images/a.svg', 'images/b.d2']);
  assert.deepEqual(sourcesMissingImage(root, ['images/a.d2', 'images/b.d2']), ['images/b.d2']);
});

test('a changed source whose image did not change is reported', () => {
  const changed = ['images/a.d2', 'images/a.svg', 'images/b.d2', 'README.md'];
  assert.deepEqual(sourcesChangedWithoutImage(changed), ['images/b.d2']);
});

test('a changed source that still renders the same needs no new image', () => {
  const changed = ['images/a.d2', 'images/b.d2'];
  const outputChanged = (source) => source === 'images/b.d2';
  assert.deepEqual(sourcesChangedWithoutImage(changed, outputChanged), ['images/b.d2']);
});

test('a change that touches no diagram source reports nothing', () => {
  assert.deepEqual(sourcesChangedWithoutImage(['README.md', 'images/a.svg']), []);
});
