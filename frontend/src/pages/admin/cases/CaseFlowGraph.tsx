import beslismomentIcon from '@/assets/icons/beslismoment.svg';
import completedIcon from '@/assets/icons/casus-afgerond.svg';
import failedIcon from '@/assets/icons/casus-beeindigd.svg';
import introductieIcon from '@/assets/icons/introductie.svg';
import meerkeuzevraagIcon from '@/assets/icons/meerkeuzevraag.svg';
import situatieIcon from '@/assets/icons/situatie.svg';
import { type CaseQuestion, FIXED_STEPS, optionTarget } from '@/pages/admin/cases/caseGraph.ts';

const NODE_WIDTH = 176;
const NODE_HEIGHT = 48;
const GAP_X = 24;
const GAP_Y = 36;

interface GraphNode {
  id: string;
  label: string;
  icon: string;
  /** The editor step the node opens; end nodes have none. */
  step: number | null;
  layer: number;
  muted?: boolean;
}

interface GraphEdge {
  from: string;
  to: string;
  failed: boolean;
}

interface CaseFlowGraphProps {
  questions: CaseQuestion[];
  startQuestionId: string | null;
  currentStep: number;
  onSelect: (step: number) => void;
}

/**
 * The overview of a case: the fixed steps, every question in the order a trainee meets them, and where each answer
 * leads. Questions are drawn in layers by their distance from the start question.
 */
export default function CaseFlowGraph({ questions, startQuestionId, currentStep, onSelect }: CaseFlowGraphProps) {
  const nodes: GraphNode[] = [
    { id: 'intro', label: FIXED_STEPS[0], icon: introductieIcon, step: 0, layer: 0 },
    { id: 'terms', label: FIXED_STEPS[1], icon: introductieIcon, step: 1, layer: 1 },
    { id: 'situation', label: FIXED_STEPS[2], icon: situatieIcon, step: 2, layer: 2 },
  ];
  const edges: GraphEdge[] = [
    { from: 'intro', to: 'terms', failed: false },
    { from: 'terms', to: 'situation', failed: false },
  ];

  const maxDepth = questions.reduce((max, item) => Math.max(max, item.depth ?? 0), 0);
  const hasUnreachable = questions.some((item) => item.depth === null);
  const endLayer = 3 + maxDepth + 1;

  questions.forEach((item, index) => {
    nodes.push({
      id: item.question.uuid,
      label: item.label,
      icon: item.decision ? beslismomentIcon : meerkeuzevraagIcon,
      step: 3 + index,
      layer: item.depth === null ? endLayer + 1 : 3 + item.depth,
      muted: item.depth === null,
    });

    for (const option of item.options) {
      const target = optionTarget(option);
      const to = target.type === 'question' ? target.id : target.type;
      if (!edges.some((edge) => edge.from === item.question.uuid && edge.to === to)) {
        edges.push({ from: item.question.uuid, to, failed: target.type === 'failed' });
      }
    }
  });

  if (startQuestionId && questions.some((item) => item.question.uuid === startQuestionId)) {
    edges.push({ from: 'situation', to: startQuestionId, failed: false });
  }

  if (questions.length > 0) {
    nodes.push({ id: 'completed', label: 'Casus afgerond', icon: completedIcon, step: null, layer: endLayer });
    nodes.push({ id: 'failed', label: 'Casus beëindigd', icon: failedIcon, step: null, layer: endLayer });
  }

  // Lay out every layer centred
  const layers = new Map<number, GraphNode[]>();
  for (const node of nodes) layers.set(node.layer, [...(layers.get(node.layer) ?? []), node]);
  const layerIndexes = [...layers.keys()].sort((a, b) => a - b);
  const widest = Math.max(...[...layers.values()].map((layer) => layer.length));
  const width = widest * NODE_WIDTH + (widest - 1) * GAP_X;

  const position = new Map<string, { x: number; y: number }>();
  layerIndexes.forEach((layerIndex, row) => {
    const layer = layers.get(layerIndex)!;
    const layerWidth = layer.length * NODE_WIDTH + (layer.length - 1) * GAP_X;
    layer.forEach((node, column) => {
      position.set(node.id, {
        x: (width - layerWidth) / 2 + column * (NODE_WIDTH + GAP_X),
        y: row * (NODE_HEIGHT + GAP_Y) + (hasUnreachable && layerIndex > endLayer ? GAP_Y : 0),
      });
    });
  });
  const height =
    layerIndexes.length * (NODE_HEIGHT + GAP_Y) - GAP_Y + (hasUnreachable ? GAP_Y : 0);

  return (
    <div className='overflow-x-auto'>
      <div className='relative mx-auto' style={{ width, height }}>
        <svg className='absolute inset-0' width={width} height={height} aria-hidden>
          <defs>
            <marker id='arrow' viewBox='0 0 10 10' refX='9' refY='5' markerWidth='7' markerHeight='7' orient='auto'>
              <path d='M0 0L10 5L0 10z' fill='var(--color-border-strong)' />
            </marker>
            <marker id='arrow-failed' viewBox='0 0 10 10' refX='9' refY='5' markerWidth='7' markerHeight='7' orient='auto'>
              <path d='M0 0L10 5L0 10z' fill='var(--color-status-danger)' />
            </marker>
          </defs>
          {edges.map((edge) => {
            const from = position.get(edge.from);
            const to = position.get(edge.to);
            if (!from || !to) return null;

            const x1 = from.x + NODE_WIDTH / 2;
            const y1 = from.y + NODE_HEIGHT;
            const x2 = to.x + NODE_WIDTH / 2;
            const y2 = to.y;
            // Edges back up (a loop to an earlier question) bend around the side
            const path =
              y2 > y1
                ? `M${x1} ${y1} C${x1} ${(y1 + y2) / 2} ${x2} ${(y1 + y2) / 2} ${x2} ${y2}`
                : `M${from.x + NODE_WIDTH} ${from.y + NODE_HEIGHT / 2} C${from.x + NODE_WIDTH + 60} ${from.y} ${to.x + NODE_WIDTH + 60} ${to.y + NODE_HEIGHT} ${to.x + NODE_WIDTH} ${to.y + NODE_HEIGHT / 2}`;

            return (
              <path
                key={`${edge.from}-${edge.to}`}
                d={path}
                fill='none'
                stroke={edge.failed ? 'var(--color-status-danger)' : 'var(--color-border-strong)'}
                strokeWidth={1.5}
                strokeDasharray={edge.failed ? '4 4' : undefined}
                markerEnd={edge.failed ? 'url(#arrow-failed)' : 'url(#arrow)'}
              />
            );
          })}
        </svg>

        {nodes.map((node) => {
          const { x, y } = position.get(node.id)!;
          const active = node.step === currentStep;
          const className = [
            'absolute flex items-center gap-2 rounded-[var(--radius-s)] border bg-card px-3 text-left text-sm font-semibold',
            active ? 'border-2 border-brand shadow-[var(--shadow-card)]' : 'border-line',
            node.muted ? 'border-dashed text-ink-muted' : '',
            node.step !== null ? 'cursor-pointer hover:border-line-strong' : '',
          ].join(' ');
          const style = { left: x, top: y, width: NODE_WIDTH, height: NODE_HEIGHT };
          const content = (
            <>
              <img src={node.icon} alt='' width={20} height={20} />
              <span className='truncate'>{node.label}</span>
            </>
          );

          return node.step !== null ? (
            <button
              key={node.id}
              type='button'
              className={className}
              style={style}
              aria-current={active ? 'step' : undefined}
              title={node.muted ? `${node.label} (niet bereikbaar)` : node.label}
              onClick={() => onSelect(node.step!)}
            >
              {content}
            </button>
          ) : (
            <div key={node.id} className={className} style={style}>
              {content}
            </div>
          );
        })}
      </div>
      {hasUnreachable && (
        <p className='mt-3 text-center text-sm text-ink-secondary'>
          Gestippelde vragen zijn niet bereikbaar: geen antwoord verwijst ernaar.
        </p>
      )}
    </div>
  );
}
