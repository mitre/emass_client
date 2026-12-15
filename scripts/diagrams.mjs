#!/usr/bin/env node
// Renders and checks the repository's diagrams.
//
// The rule: every D2 source `<name>.d2` under the diagram directories renders to
// `<name>.svg` beside it. A new diagram needs no change here or in CI; adding
// the `.d2` file is enough.
//
//   npm run diagrams          render every source to its image
//   npm run diagrams:check    fail if a source has no image, does not render, or
//                             (given a base commit) changed without its image
//
// Requires the `d2` command: https://d2lang.com/

import { execFileSync } from 'node:child_process';
import { chmodSync, existsSync, mkdtempSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { basename, dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

/** Directories, relative to the repository root, that hold diagram sources. */
export const DIAGRAM_DIRS = ['images'];

/** The image a diagram source renders to: same name, same directory. */
export function imagePathFor(source) {
  return source.replace(/\.d2$/, '.svg');
}

/** Every `.d2` file under `dirs`, as sorted repository-relative paths. */
export function findSources(root, dirs = DIAGRAM_DIRS) {
  const found = [];
  const walk = (dir) => {
    if (!existsSync(dir)) return;
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const path = join(dir, entry.name);
      if (entry.isDirectory()) walk(path);
      else if (entry.name.endsWith('.d2')) found.push(relative(root, path).split(sep).join('/'));
    }
  };
  for (const dir of dirs) walk(join(root, dir));
  return found.sort();
}

/** Sources that have no rendered image beside them. */
export function sourcesMissingImage(root, sources) {
  return sources.filter((source) => !existsSync(join(root, imagePathFor(source))));
}

/**
 * Of the files a change touches, the diagram sources that need a new image and
 * did not get one. `outputChanged(source)` says whether the change alters what
 * the source renders to; an edit to a comment does not, and needs no new image.
 */
export function sourcesChangedWithoutImage(changedFiles, outputChanged = () => true) {
  const changed = new Set(changedFiles);
  return changedFiles.filter(
    (file) => file.endsWith('.d2') && !changed.has(imagePathFor(file)) && outputChanged(file),
  );
}

function d2(args, root) {
  execFileSync('d2', args, { cwd: root, stdio: ['ignore', 'ignore', 'inherit'] });
}

/**
 * Render one source to one image. D2 writes its output readable by the owner
 * only; an image is a published file, so it is made readable by everyone.
 */
export function renderDiagram(root, source, output) {
  d2([source, output], root);
  chmodSync(join(root, output), 0o644);
}

function git(args, root) {
  return execFileSync('git', args, { cwd: root, stdio: ['ignore', 'pipe', 'ignore'] });
}

function changedFilesSince(base, root) {
  return git(['diff', '--name-only', `${base}...HEAD`], root).toString().split('\n').filter(Boolean);
}

/**
 * Whether a source renders differently now than it did at `base`. Both versions
 * are rendered here, with the same D2, so the answer does not depend on which
 * D2 version drew the committed image.
 */
function rendersDifferently(source, base, root, scratch) {
  let before;
  try {
    before = git(['show', `${base}:${source}`], root);
  } catch {
    return true; // the source is new
  }
  const oldSource = join(scratch, `base-${basename(source)}`);
  const oldImage = join(scratch, `base-${basename(imagePathFor(source))}`);
  const newImage = join(scratch, basename(imagePathFor(source)));
  writeFileSync(oldSource, before);
  try {
    d2([oldSource, oldImage], root);
    return !readFileSync(oldImage).equals(readFileSync(newImage));
  } catch {
    return true;
  }
}

function check(root, sources, base) {
  const problems = [];
  for (const source of sourcesMissingImage(root, sources)) {
    problems.push(`${source}: no rendered image; run "npm run diagrams" and commit ${imagePathFor(source)}`);
  }
  // Render to a scratch directory, so a check never alters the working tree.
  const scratch = mkdtempSync(join(tmpdir(), 'diagrams-check-'));
  for (const source of sources) {
    try {
      d2([source, join(scratch, basename(imagePathFor(source)))], root);
    } catch {
      problems.push(`${source}: does not render`);
    }
  }
  if (base) {
    const mergeBase = git(['merge-base', base, 'HEAD'], root).toString().trim();
    const outputChanged = (source) => rendersDifferently(source, mergeBase, root, scratch);
    for (const source of sourcesChangedWithoutImage(changedFilesSince(base, root), outputChanged)) {
      problems.push(`${source}: changed, but ${imagePathFor(source)} was not re-rendered; run "npm run diagrams"`);
    }
  }
  return problems;
}

function main(argv) {
  const root = join(dirname(fileURLToPath(import.meta.url)), '..');
  const sources = findSources(root);
  if (!argv.includes('--check')) {
    for (const source of sources) {
      renderDiagram(root, source, imagePathFor(source));
      console.log(`rendered ${source} -> ${imagePathFor(source)}`);
    }
    return 0;
  }
  // The commit a pull request is based on, when CI provides one.
  const problems = check(root, sources, process.env.DIAGRAMS_BASE);
  for (const problem of problems) console.error(problem);
  if (problems.length === 0) console.log(`${sources.length} diagram(s) checked.`);
  return problems.length === 0 ? 0 : 1;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  process.exit(main(process.argv.slice(2)));
}
