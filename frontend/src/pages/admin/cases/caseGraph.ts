import type { Option, Question } from '@/lib/types/api.ts';
import { bySortIndex } from '@/pages/admin/useCms.ts';

export type Target = { type: 'question'; id: string } | { type: 'completed' } | { type: 'failed' };

/** Mirrors `SubmitQuestion` in the courses service: where choosing this option leads. */
export function optionTarget(option: Option): Target {
  if (!option.is_correct) return { type: 'failed' };
  if (option.ends_case || !option.next_question_uuid) return { type: 'completed' };
  return { type: 'question', id: option.next_question_uuid };
}

/**
 * Everywhere answering a question can lead. A MULTIPLE_ANSWER question is only right when all of its correct options
 * are chosen, and then the first of them decides what comes next. `options` must be in display order.
 */
export function questionTargets(question: Question, options: Option[]): Target[] {
  if (question.type !== 'MULTIPLE_ANSWER') return options.map(optionTarget);

  const deciding = options.find((option) => option.is_correct);
  return [...(deciding ? [optionTarget(deciding)] : []), ...(options.length > 0 ? [{ type: 'failed' as const }] : [])];
}

export interface CaseQuestion {
  question: Question;
  options: Option[];
  /** "Vraag 2" or "Beslismoment 1". */
  label: string;
  /** A question whose correct answers lead to different places. */
  decision: boolean;
  /** Distance from the start question; null when the trainee can never reach it. */
  depth: number | null;
}

/**
 * Orders the questions of a case as a trainee meets them: breadth-first from the start question along the options.
 * Questions that can't be reached come last, so they are still editable.
 */
export function buildCaseQuestions(startQuestionId: string | null, questions: Question[], options: Option[]) {
  const optionsOf = new Map<string, Option[]>();
  for (const question of questions) optionsOf.set(question.uuid, []);
  for (const option of options) optionsOf.get(option.question_uuid)?.push(option);
  for (const list of optionsOf.values()) list.sort(bySortIndex);

  const depth = new Map<string, number>();
  const queue: string[] = [];
  if (startQuestionId && optionsOf.has(startQuestionId)) {
    depth.set(startQuestionId, 0);
    queue.push(startQuestionId);
  }

  const questionById = new Map(questions.map((question) => [question.uuid, question]));
  while (queue.length > 0) {
    const id = queue.shift()!;
    for (const target of questionTargets(questionById.get(id)!, optionsOf.get(id) ?? [])) {
      if (target.type === 'question' && optionsOf.has(target.id) && !depth.has(target.id)) {
        depth.set(target.id, depth.get(id)! + 1);
        queue.push(target.id);
      }
    }
  }

  const reachable = [...depth.keys()].map((id) => questions.find((question) => question.uuid === id)!);
  const unreachable = questions.filter((question) => !depth.has(question.uuid));

  let questionCount = 0;
  let decisionCount = 0;

  return [...reachable, ...unreachable].map((question): CaseQuestion => {
    const questionOptions = optionsOf.get(question.uuid) ?? [];
    const targets = new Set(
      questionTargets(question, questionOptions)
        .filter((target) => target.type !== 'failed')
        .map((target) => (target.type === 'question' ? target.id : target.type)),
    );
    const decision = targets.size > 1;

    return {
      question,
      options: questionOptions,
      decision,
      label: decision ? `Beslismoment ${++decisionCount}` : `Vraag ${++questionCount}`,
      depth: depth.get(question.uuid) ?? null,
    };
  });
}

/** The fixed steps before the questions, in the order of the design. */
export const FIXED_STEPS = ['Introductie', 'Begrippenlijst', 'Situatie'] as const;
