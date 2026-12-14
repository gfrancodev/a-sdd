// Skills: the procedures the agent loads per phase, searchable by name and keyword.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { number, sentence } from '../core/format.js';
import { pageHead, panel, table, field, search, select, unavailable, link } from '../components/ui.js';
import { exportActions } from './shared.js';

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Platform', title: 'Skills', lede: 'One public skill is the entry point; the rest are loaded by phase when the workflow asks for them.', actions: exportActions('Skills') });
  const answer = await ctx.attempt(paths.skills);
  if (!answer.ok) return [head, unavailable(answer, 'The skill registry')];
  const skills = answer.value.skills ?? [];
  const { q = '', category = '' } = ctx.params;
  const needle = q.toLowerCase();
  const categories = [...new Set(skills.map((skill) => skill.category))].sort();
  const visible = skills.filter((skill) => (!category || skill.category === category)
    && (!needle || [skill.id, skill.description, ...(skill.keywords ?? [])].some((value) => String(value).toLowerCase().includes(needle))));
  return [
    head,
    h('div', { class: 'toolbar', role: 'search' },
      field('Search', search(q, (value) => ctx.update({ q: value || undefined }), 'Name or keyword'), true),
      field('Category', select([['', 'All categories'], ...categories.map((value) => [value, sentence(value)])], category, (value) => ctx.update({ category: value || undefined }))),
      h('p', { class: 'toolbar-count', role: 'status' }, `${number(visible.length)} of ${number(skills.length)}`)),
    panel({
      title: 'Skills', flush: true,
      body: table({
        caption: 'Skills of the plugin with when the agent uses each',
        rows: visible,
        columns: [
          { label: 'Skill', cell: (skill) => (skill.path ? link('documents', { scope: 'plugin', path: skill.path }, h('span', { class: 'id' }, skill.id)) : h('span', { class: 'id' }, skill.id)) },
          { label: 'Category', cell: (skill) => sentence(skill.category) },
          { label: 'Visibility', cell: (skill) => h('span', { class: 'tag' }, skill.visibility) },
          { label: 'Description', wrap: true, cell: (skill) => h('span', null, skill.description, skill.when ? h('span', { class: 'muted small' }, ` When: ${skill.when}`) : null) },
        ],
      }),
    }),
  ];
}
