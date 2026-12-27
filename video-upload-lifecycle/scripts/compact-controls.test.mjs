import assert from 'node:assert/strict';
import test from 'node:test';
import { compactControls } from './compact-controls.mjs';

const edge = (from, to, label = '', dotted = false) => ({ from, to, label, dotted });

test('optional bypass keeps the No condition and the executable branch', () => {
  const original = [edge('choice', 'skip', 'No'), edge('skip', 'next'),
    edge('choice', 'work', 'Yes'), edge('work', 'next')];
  const result = compactControls(original, ['skip']);
  assert.deepEqual(result.edges, [edge('choice', 'next', 'No'),
    edge('choice', 'work', 'Yes'), edge('work', 'next')]);
  assert.deepEqual([...result.removed], ['skip']);
  assert.equal(original[0].to, 'skip');
});

test('loop exit and cross-routine stop signal retain their labels and routing', () => {
  const result = compactControls([edge('loop', 'done', 'Done'),
    edge('attempt', 'done', 'Attempt ended', true), edge('done', 'stop'),
    edge('loop', 'renew', 'Run'), edge('renew', 'loop', 'Recheck')], ['done']);
  assert.deepEqual(result.edges, [edge('loop', 'stop', 'Done'),
    edge('attempt', 'stop', 'Attempt ended', true), edge('loop', 'renew', 'Run'),
    edge('renew', 'loop', 'Recheck')]);
});

test('a single loop-exit handoff keeps both ordered conditions and dotted routing', () => {
  assert.deepEqual(compactControls([edge('loop', 'done', 'Done'),
    edge('done', 'complete', 'Creator completes', true)], ['done']).edges,
  [edge('loop', 'complete', 'Done; Creator completes', true)]);
});

test('branching, multi-input conditional and self exits are not collapsed', () => {
  for (const original of [[edge('a', 'x'), edge('b', 'x'), edge('x', 'c', 'Confirm')],
    [edge('a', 'x'), edge('x', 'b'), edge('x', 'c')],
    [edge('a', 'x'), edge('x', 'x')]]) {
    assert.deepEqual(compactControls(original, ['x']).edges, original);
    assert.equal(compactControls(original, ['x']).removed.size, 0);
  }
});

test('chains collapse while non-candidate parallel joins remain explicit', () => {
  const result = compactControls([edge('a', 'skip', 'No'), edge('skip', 'done'),
    edge('done', 'join'), edge('b', 'join'), edge('join', 'next')], ['skip', 'done']);
  assert.deepEqual(result.edges, [edge('a', 'join', 'No'),
    edge('b', 'join'), edge('join', 'next')]);
});
