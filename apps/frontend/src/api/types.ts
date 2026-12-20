export interface BoardSummary {
  readonly id: string;
  readonly title: string;
  readonly description: string;
  readonly columnCount: number;
  readonly cardCount: number;
  readonly createdAt: string;
  readonly updatedAt: string;
}

export interface Board {
  readonly id: string;
  readonly title: string;
  readonly description: string;
  readonly createdAt: string;
  readonly updatedAt: string;
}

export interface Card {
  readonly id: string;
  readonly columnId: string;
  readonly title: string;
  readonly description: string;
  readonly position: number;
  readonly createdAt: string;
  readonly updatedAt: string;
}

export interface Column {
  readonly id: string;
  readonly boardId: string;
  readonly title: string;
  readonly position: number;
  readonly createdAt: string;
  readonly updatedAt: string;
}

export interface ColumnWithCards extends Column {
  readonly cards: readonly Card[];
}

export interface BoardDetail extends Board {
  readonly columns: readonly ColumnWithCards[];
}

export interface CreateBoardRequest {
  readonly title: string;
  readonly description?: string;
  readonly withDefaultColumns?: boolean;
}

export interface UpdateBoardRequest {
  readonly title?: string;
  readonly description?: string;
}

export interface CreateColumnRequest {
  readonly title: string;
  readonly position?: number;
}

export interface UpdateColumnRequest {
  readonly title?: string;
  readonly position?: number;
}

export interface CreateCardRequest {
  readonly title: string;
  readonly description?: string;
  readonly position?: number;
}

export interface UpdateCardRequest {
  readonly title?: string;
  readonly description?: string;
}

export interface MoveCardRequest {
  readonly targetColumnId: string;
  readonly position?: number;
}

export interface ProblemFieldError {
  readonly location?: string;
  readonly message: string;
}

export interface ProblemDetails {
  readonly type: string;
  readonly title: string;
  readonly status: number;
  readonly detail: string;
  readonly instance?: string;
  readonly code: string;
  readonly errors: readonly ProblemFieldError[];
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly title: string;
  readonly detail: string;
  readonly errors: readonly ProblemFieldError[];

  constructor(problem: ProblemDetails) {
    super(problem.detail);
    this.name = 'ApiError';
    this.status = problem.status;
    this.code = problem.code;
    this.title = problem.title;
    this.detail = problem.detail;
    this.errors = problem.errors;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function readString(obj: Record<string, unknown>, key: string, fallback?: string): string {
  const value = obj[key];
  if (typeof value === 'string') {
    return value;
  }
  if (fallback !== undefined) {
    return fallback;
  }
  throw new Error(`Invalid API response: expected string field "${key}"`);
}

function readNumber(obj: Record<string, unknown>, key: string): number {
  const value = obj[key];
  if (typeof value === 'number' && Number.isFinite(value)) {
    return value;
  }
  throw new Error(`Invalid API response: expected number field "${key}"`);
}

export function parseCard(input: unknown): Card {
  if (!isRecord(input)) {
    throw new Error('Invalid API response: expected card object');
  }
  return {
    id: readString(input, 'id'),
    columnId: readString(input, 'columnId'),
    title: readString(input, 'title'),
    description: readString(input, 'description', ''),
    position: readNumber(input, 'position'),
    createdAt: readString(input, 'createdAt'),
    updatedAt: readString(input, 'updatedAt'),
  };
}

export function parseColumn(input: unknown): Column {
  if (!isRecord(input)) {
    throw new Error('Invalid API response: expected column object');
  }
  return {
    id: readString(input, 'id'),
    boardId: readString(input, 'boardId'),
    title: readString(input, 'title'),
    position: readNumber(input, 'position'),
    createdAt: readString(input, 'createdAt'),
    updatedAt: readString(input, 'updatedAt'),
  };
}

export function parseColumnWithCards(input: unknown): ColumnWithCards {
  if (!isRecord(input)) {
    throw new Error('Invalid API response: expected column object');
  }
  const base = parseColumn(input);
  const rawCards = Array.isArray(input.cards) ? input.cards : [];
  return {
    ...base,
    cards: rawCards.map(parseCard),
  };
}

export function parseBoard(input: unknown): Board {
  if (!isRecord(input)) {
    throw new Error('Invalid API response: expected board object');
  }
  return {
    id: readString(input, 'id'),
    title: readString(input, 'title'),
    description: readString(input, 'description', ''),
    createdAt: readString(input, 'createdAt'),
    updatedAt: readString(input, 'updatedAt'),
  };
}

export function parseBoardSummary(input: unknown): BoardSummary {
  if (!isRecord(input)) {
    throw new Error('Invalid API response: expected board summary object');
  }
  const base = parseBoard(input);
  return {
    ...base,
    columnCount: readNumber(input, 'columnCount'),
    cardCount: readNumber(input, 'cardCount'),
  };
}

export function parseBoardList(input: unknown): BoardSummary[] {
  if (!isRecord(input) || !Array.isArray(input.items)) {
    throw new Error('Invalid API response: expected board list with items array');
  }
  return input.items.map(parseBoardSummary);
}

export function parseBoardDetail(input: unknown): BoardDetail {
  if (!isRecord(input)) {
    throw new Error('Invalid API response: expected board detail object');
  }
  const base = parseBoard(input);
  const rawColumns = Array.isArray(input.columns) ? input.columns : [];
  return {
    ...base,
    columns: rawColumns.map(parseColumnWithCards),
  };
}

export function parseProblemDetails(input: unknown, fallbackStatus: number, fallbackTitle: string): ProblemDetails {
  if (!isRecord(input)) {
    return {
      type: 'about:blank',
      title: fallbackTitle,
      status: fallbackStatus,
      detail: fallbackTitle,
      code: 'HTTP_ERROR',
      errors: [],
    };
  }

  const rawErrors = Array.isArray(input.errors) ? input.errors : [];
  const errors: ProblemFieldError[] = rawErrors
    .filter(isRecord)
    .map((item) => ({
      location: typeof item.location === 'string' ? item.location : undefined,
      message: typeof item.message === 'string' ? item.message : 'Invalid value',
    }));

  return {
    type: readString(input, 'type', 'about:blank'),
    title: readString(input, 'title', fallbackTitle),
    status: typeof input.status === 'number' ? input.status : fallbackStatus,
    detail: readString(input, 'detail', fallbackTitle),
    instance: typeof input.instance === 'string' ? input.instance : undefined,
    code: readString(input, 'code', 'HTTP_ERROR'),
    errors,
  };
}
