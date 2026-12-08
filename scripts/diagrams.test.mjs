// Tests for the diagram rules in scripts/diagrams.mjs. Run with `npm test`.
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import {
  findSources,
  imagePathFor,
  renderDiagram,
  sourcesChangedWithoutImage,
  sourcesMissingImage,
} from './diagrams.mjs';

const d2Installed = spawnSync('d2', ['--version']).status === 0;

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

// D2 writes its output readable by the owner only. A site build that copies the
// image as another user then cannot read it, which failed the Pages upload.
test('a rendered image is readable by everyone', { skip: !d2Installed && 'd2 is not installed' }, () => {
  const root = repoWith(['images/a.d2']);
  writeFileSync(join(root, 'images/a.d2'), 'x -> y\n');
  renderDiagram(root, 'images/a.d2', 'images/a.svg');
  assert.equal(statSync(join(root, 'images/a.svg')).mode & 0o777, 0o644);
});
