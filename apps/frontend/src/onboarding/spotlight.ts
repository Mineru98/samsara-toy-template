export const SPOTLIGHT_STORAGE_KEY = 'workboard.spotlight.seen.v1';

export type SpotlightPlacement = 'top' | 'bottom' | 'left' | 'right';

export interface SpotlightStep {
  readonly id: string;
  readonly selector: string;
  readonly title: string;
  readonly description: string;
  readonly placement: SpotlightPlacement;
}

export interface SpotlightRect {
  readonly top: number;
  readonly left: number;
  readonly width: number;
  readonly height: number;
}

export interface SpotlightSize {
  readonly width: number;
  readonly height: number;
}

export interface SpotlightPopoverPosition {
  readonly top: number;
  readonly left: number;
  readonly placement: SpotlightPlacement;
  readonly arrowOffset: number;
}

export const BOARD_SPOTLIGHT_STEPS: readonly SpotlightStep[] = [
  {
    id: 'board-actions',
    selector: '[data-spotlight="board-actions"]',
    title: '보드 만들기와 관리',
    description:
      '새 보드를 추가하거나 현재 보드의 이름과 설명을 수정할 수 있습니다. 여러 보드는 왼쪽 탭에서 바로 전환합니다.',
    placement: 'bottom',
  },
  {
    id: 'column-header',
    selector: '[data-spotlight="column-header"]',
    title: '업무 단계별 컬럼',
    description:
      '할 일, 진행 중, 완료처럼 흐름에 맞춰 작업을 나눕니다. 오른쪽 아이콘으로 컬럼 순서와 이름을 바꿀 수 있습니다.',
    placement: 'bottom',
  },
  {
    id: 'first-card',
    selector: '[data-spotlight="first-card"]',
    title: '카드 이동과 수정',
    description:
      '하단 버튼이나 컬럼 선택으로 카드를 다른 단계로 옮기고 순서를 바꿀 수 있습니다. 수정과 삭제도 바로 반영됩니다.',
    placement: 'right',
  },
  {
    id: 'add-card',
    selector: '[data-spotlight="add-card"]',
    title: '새 작업 카드 추가',
    description: '각 컬럼 아래 버튼으로 새로운 할 일을 빠르게 등록해 보세요.',
    placement: 'top',
  },
  {
    id: 'add-column',
    selector: '[data-spotlight="add-column"]',
    title: '새 컬럼 추가',
    description: '검토 중, 배포 대기처럼 업무 방식에 맞는 단계를 자유롭게 추가할 수 있습니다.',
    placement: 'left',
  },
];

function getDefaultStorage(): Storage | null {
  try {
    return typeof window !== 'undefined' ? window.localStorage : null;
  } catch {
    return null;
  }
}

export function hasSeenSpotlight(
  storage: Pick<Storage, 'getItem'> | null = getDefaultStorage(),
): boolean {
  if (!storage) {
    return false;
  }
  try {
    return storage.getItem(SPOTLIGHT_STORAGE_KEY) === '1';
  } catch {
    return false;
  }
}

export function markSpotlightSeen(
  storage: Pick<Storage, 'setItem'> | null = getDefaultStorage(),
): void {
  if (!storage) {
    return;
  }
  try {
    storage.setItem(SPOTLIGHT_STORAGE_KEY, '1');
  } catch {
    // Ignore storage quota or private-mode restrictions.
  }
}

const CANDIDATE_ORDER: Readonly<Record<SpotlightPlacement, readonly SpotlightPlacement[]>> = {
  bottom: ['bottom', 'top', 'right', 'left'],
  top: ['top', 'bottom', 'right', 'left'],
  right: ['right', 'left', 'bottom', 'top'],
  left: ['left', 'right', 'bottom', 'top'],
};

function clamp(value: number, min: number, max: number): number {
  if (max < min) {
    return min;
  }
  return Math.min(Math.max(value, min), max);
}

export function computePopoverPosition(
  target: SpotlightRect,
  popover: SpotlightSize,
  viewport: SpotlightSize,
  preferred: SpotlightPlacement,
  gap = 14,
  margin = 16,
): SpotlightPopoverPosition {
  const space: Readonly<Record<SpotlightPlacement, number>> = {
    bottom: viewport.height - margin - (target.top + target.height + gap),
    top: target.top - gap - margin,
    right: viewport.width - margin - (target.left + target.width + gap),
    left: target.left - gap - margin,
  };

  const fits = (placement: SpotlightPlacement): boolean => {
    if (placement === 'top' || placement === 'bottom') {
      return space[placement] >= popover.height;
    }
    return space[placement] >= popover.width;
  };

  const candidates =
    viewport.width < 640
      ? (['bottom', 'top', 'right', 'left'] as const)
      : CANDIDATE_ORDER[preferred];

  let resolved: SpotlightPlacement = candidates[0] ?? 'bottom';
  const firstFitting = candidates.find(fits);
  if (firstFitting) {
    resolved = firstFitting;
  } else {
    resolved = candidates.reduce((best, candidate) =>
      space[candidate] > space[best] ? candidate : best,
    );
  }

  const targetCenterX = target.left + target.width / 2;
  const targetCenterY = target.top + target.height / 2;

  let rawTop: number;
  let rawLeft: number;
  switch (resolved) {
    case 'bottom':
      rawTop = target.top + target.height + gap;
      rawLeft = targetCenterX - popover.width / 2;
      break;
    case 'top':
      rawTop = target.top - gap - popover.height;
      rawLeft = targetCenterX - popover.width / 2;
      break;
    case 'right':
      rawTop = targetCenterY - popover.height / 2;
      rawLeft = target.left + target.width + gap;
      break;
    case 'left':
      rawTop = targetCenterY - popover.height / 2;
      rawLeft = target.left - gap - popover.width;
      break;
  }

  const maxLeft = Math.max(margin, viewport.width - popover.width - margin);
  const maxTop = Math.max(margin, viewport.height - popover.height - margin);
  const left = clamp(rawLeft, margin, maxLeft);
  const top = clamp(rawTop, margin, maxTop);

  const arrowOffset =
    resolved === 'top' || resolved === 'bottom'
      ? clamp(targetCenterX - left, 22, Math.max(22, popover.width - 22))
      : clamp(targetCenterY - top, 22, Math.max(22, popover.height - 22));

  return { top, left, placement: resolved, arrowOffset };
}
