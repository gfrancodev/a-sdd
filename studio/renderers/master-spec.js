// Master specification and the elements specifications share: objectives, requirements,
// acceptance criteria, risks, architecture, dependencies and the demand record.

import { h } from '../core/dom.js';
import { sentence } from '../core/format.js';
import { elements, childNamed, childText, childrenNamed } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { href } from '../core/router.js';
import { status, mark } from '../components/ui.js';
import { riskMatrix } from '../components/risk-matrix.js';
import { section, prose, leafRows, attributes, documentHead } from './common.js';
import { taskSpecification } from './task-spec.js';

function masterSpecification(element, rc) {
  const metadata = childNamed(element, 'metadata');
  const approval = childNamed(metadata, 'approval');
  const title = childText(metadata, 'title') || rc.attr(element, 'id');
  return h('article', { class: 'doc' },
    documentHead(element, rc, title, [
      ['Demand', element.getAttribute('demand') ? h('a', { class: 'link id', href: href('overview', { demand: element.getAttribute('demand') }) }, rc.attr(element, 'demand')) : ''],
      ['Workflow', childText(metadata, 'workflow')],
      ['Complexity', childText(metadata, 'complexity')],
      ['Risk', childText(metadata, 'risk')],
      ['Source', childText(metadata, 'source') ? rc.reference(childText(metadata, 'source')) : ''],
      ['Approval', approval ? `${rc.text(approval)} (${rc.attr(approval, 'authority')}, ${rc.attr(approval, 'basis')})` : ''],
    ]),
    rc.children(element, ['metadata']));
}

function specificationDocument(element, rc) {
  return element.getAttribute('type') === 'task' ? taskSpecification(element, rc) : masterSpecification(element, rc);
}

function objectiveList(element, rc) {
  return section(element, rc, {
    body: h('ol', { class: 'objectives' }, childrenNamed(element, 'objective').map((objective) =>
      h('li', { class: 'objective-item', id: objective.getAttribute('id') ? `doc-${objective.getAttribute('id')}` : null },
        h('span', { class: 'id' }, objective.getAttribute('id') ?? ''),
        h('p', null, rc.text(objective))))),
  });
}

function objective(element, rc) {
  // A lone objective, as in a task specification or a demand: the statement of the work.
  if (element.parentElement?.localName === 'objectives') return h('p', null, rc.text(element));
  return section(element, rc, { body: h('p', { class: 'doc-objective' }, rc.text(element)) });
}

function requirementRows(group, rc) {
  return h('ul', { class: 'ledger doc-list' }, elements(group).map((item) => h('li', { id: item.getAttribute('id') ? `doc-${item.getAttribute('id')}` : null },
    h('span', { class: 'id' }, item.getAttribute('id') ?? ''),
    h('div', { class: 'ledger-body' }, rc.text(item)),
    h('div', { class: 'refs' }, [...item.attributes].filter((attribute) => !['id'].includes(attribute.name))
      .map((attribute) => h('span', { title: attribute.name }, rc.attr(item, attribute.name)))))));
}

function requirementList(element, rc) {
  const groups = elements(element).filter((child) => child.children.length > 0);
  const loose = elements(element).filter((child) => child.children.length === 0);
  return section(element, rc, {
    body: h('div', { class: 'stack' },
      loose.length ? requirementRows(element, rc) : null,
      groups.map((group) => h('div', { class: 'stack-tight' },
        h('h4', { class: 'label' }, `${sentence(group.localName)} (${group.children.length})`),
        requirementRows(group, rc)))),
  });
}

/** Acceptance criteria and definition of done: what must be proven, as a checklist. */
function verificationChecklist(element, rc) {
  const items = elements(element);
  return section(element, rc, {
    body: h('ul', { class: 'checks checklist doc-list' }, items.map((item) => {
      const state = item.getAttribute('status');
      const tone = state ? undefined : 'neutral';
      return h('li', { data: { status: state ?? 'pending' } },
        state ? status(state, { label: '' }).firstChild : mark(tone),
        h('div', null,
          h('span', { class: 'cluster' },
            item.getAttribute('id') ? h('span', { class: 'id' }, item.getAttribute('id')) : null,
            h('span', null, rc.text(item))),
          h('span', { class: 'check-message' }, attributes(item, rc, ['status']).map((tag) => tag.textContent).join('  '))));
    })),
  });
}

function riskSection(element, rc) {
  const risks = childrenNamed(element, 'risk').map((risk) => ({
    id: risk.getAttribute('id') ?? '', severity: risk.getAttribute('severity') ?? 'medium',
    likelihood: risk.getAttribute('likelihood') ?? risk.getAttribute('probability') ?? '', text: rc.text(risk),
  }));
  return section(element, rc, { body: h('div', { class: 'stack' }, riskMatrix(risks), leafRows(element, rc)) });
}

function componentList(element, rc) {
  return section(element, rc, {
    body: h('dl', { class: 'components-list' }, elements(element).map((item) => [
      h('dt', { class: 'id' }, item.getAttribute('id') ?? item.localName),
      h('dd', null, rc.text(item))])),
  });
}

function dependencyList(element, rc) {
  const refs = elements(element);
  const demand = element.ownerDocument.documentElement.getAttribute('demand');
  return section(element, rc, {
    body: refs.length ? h('p', { class: 'refs' }, refs.map((ref) => {
      const value = ref.getAttribute('id') ?? ref.getAttribute('ref') ?? rc.text(ref);
      return /^TASK-/.test(value) ? h('a', { class: 'link', href: href('tasks', { demand, task: value }) }, value) : h('span', null, value);
    })) : h('p', { class: 'muted' }, 'No dependency.'),
  });
}

function implementationPlan(element, rc) {
  const approach = childNamed(element, 'technical-approach');
  const steps = childNamed(element, 'implementation-steps');
  return section(element, rc, {
    body: h('div', { class: 'stack-tight' },
      approach ? h('p', { class: 'prose' }, rc.text(approach)) : null,
      steps ? h('ol', { class: 'steps' }, elements(steps).map((step) => h('li', null, rc.text(step)))) : null,
      rc.children(element, ['technical-approach', 'implementation-steps'])),
  });
}

/** The demand record: the request as received, how it was classified and what it must prove. */
function demandRecord(element, rc) {
  const classification = childNamed(element, 'classification');
  return h('article', { class: 'doc' },
    documentHead(element, rc, childText(element, 'title') || rc.attr(element, 'id'), [
      ['State', element.getAttribute('state') ? status(rc.attr(element, 'state')) : ''],
      ['Delivery', element.getAttribute('delivery') ? `${sentence(rc.attr(element, 'delivery'))}, target ${sentence(rc.attr(element, 'delivery-target')).toLowerCase()}` : ''],
      ['Classification', classification ? [...classification.attributes].map((attribute) => `${attribute.name} ${rc.attr(classification, attribute.name)}`).join(', ') : ''],
      ['Created', rc.attr(element, 'created-at')],
      ['Updated', rc.attr(element, 'updated-at')],
    ]),
    childNamed(element, 'request') ? section(childNamed(element, 'request'), rc, { title: 'Request', body: h('blockquote', { class: 'doc-objective' }, rc.text(childNamed(element, 'request'))) }) : null,
    classification && childNamed(classification, 'rationale') ? section(classification, rc, { title: 'Why this classification', skip: [...classification.getAttributeNames()], body: prose(rc, childNamed(classification, 'rationale')) }) : null,
    rc.children(element, ['title', 'request', 'classification']));
}

defineComponent('specification-document', specificationDocument);
defineComponent('objective-list', objectiveList);
defineComponent('objective', objective);
defineComponent('requirement-list', requirementList);
defineComponent('verification-checklist', verificationChecklist);
defineComponent('risk-matrix', riskSection);
defineComponent('component-list', componentList);
defineComponent('dependency-list', dependencyList);
defineComponent('implementation-plan', implementationPlan);
defineComponent('demand-record', demandRecord);

