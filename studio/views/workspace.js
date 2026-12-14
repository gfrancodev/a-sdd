// Worktrees, Branches and Delivery read the same workspace answer (asdd workspace status --json):
// { repository, root, branch, head, upstream, ahead, behind, dirty, changed, remote,
//   worktrees: [{ path, branch, head, main, registered, owner, dirty, changed_files, locked, prunable, stale }],
//   open_resources, missing_resources }

import { paths } from '../core/api.js';

const DEMAND = /DEMAND-\d+/i;
const TASK = /TASK-(\d+)/i;

export async function workspace(ctx) {
  return ctx.attempt(paths.workspace);
}

/** The demand and task a branch name carries, by the governance naming pattern; null when none. */
export function branchLink(name) {
  const demand = String(name ?? '').match(DEMAND);
  const task = String(name ?? '').match(TASK);
  return { demand: demand ? demand[0].toUpperCase() : null, task: task ? `TASK-${task[1]}` : null };
}

/**
 * One row per branch checked out in a worktree, plus the current branch. Only the current branch
 * carries its upstream and its distance from it: the runtime reports them for that one.
 */
export function branchesOf(space) {
  const rows = new Map();
  for (const tree of space.worktrees ?? []) {
    if (!tree.branch || rows.has(tree.branch)) continue;
    rows.set(tree.branch, { name: tree.branch, head: tree.head, worktree: tree.path, dirty: tree.dirty, current: false, ...branchLink(tree.branch) });
  }
  if (space.branch) {
    rows.set(space.branch, {
      ...(rows.get(space.branch) ?? { name: space.branch, head: space.head, worktree: space.root, dirty: space.dirty, ...branchLink(space.branch) }),
      current: true, upstream: space.upstream || null, ahead: space.ahead, behind: space.behind,
    });
  }
  return [...rows.values()].sort((left, right) => Number(right.current) - Number(left.current) || left.name.localeCompare(right.name));
}
