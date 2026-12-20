import {
  ApiError,
  type Board,
  type BoardDetail,
  type BoardSummary,
  type Card,
  type Column,
  type CreateBoardRequest,
  type CreateCardRequest,
  type CreateColumnRequest,
  type MoveCardRequest,
  parseBoard,
  parseBoardDetail,
  parseBoardList,
  parseCard,
  parseColumn,
  parseProblemDetails,
  type UpdateBoardRequest,
  type UpdateCardRequest,
  type UpdateColumnRequest,
} from './types';

export const API_BASE_URL = (
  import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080'
).replace(/\/+$/, '');

export type FetchLike = (input: RequestInfo | URL, init?: RequestInit) => Promise<Response>;

export interface KanbanApiClient {
  readonly baseUrl: string;
  listBoards(query?: string): Promise<BoardSummary[]>;
  createBoard(payload: CreateBoardRequest): Promise<BoardDetail>;
  getBoard(boardId: string): Promise<BoardDetail>;
  updateBoard(boardId: string, payload: UpdateBoardRequest): Promise<Board>;
  deleteBoard(boardId: string): Promise<void>;
  createColumn(boardId: string, payload: CreateColumnRequest): Promise<Column>;
  updateColumn(columnId: string, payload: UpdateColumnRequest): Promise<Column>;
  deleteColumn(columnId: string): Promise<void>;
  createCard(columnId: string, payload: CreateCardRequest): Promise<Card>;
  updateCard(cardId: string, payload: UpdateCardRequest): Promise<Card>;
  moveCard(cardId: string, payload: MoveCardRequest): Promise<Card>;
  deleteCard(cardId: string): Promise<void>;
}

export function createApiClient(
  baseUrl: string = API_BASE_URL,
  fetchImpl: FetchLike = fetch,
): KanbanApiClient {
  const normalizedBase = baseUrl.replace(/\/+$/, '');

  async function requestJson<T>(
    path: string,
    init: RequestInit,
    parser: (data: unknown) => T,
  ): Promise<T> {
    const response = await sendRequest(path, init);
    const data: unknown = await response.json();
    return parser(data);
  }

  async function requestEmpty(path: string, init: RequestInit): Promise<void> {
    await sendRequest(path, init);
  }

  async function sendRequest(path: string, init: RequestInit): Promise<Response> {
    const headers = new Headers(init.headers);
    headers.set('Accept', 'application/json, application/problem+json');
    if (init.body !== undefined && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json');
    }

    let response: Response;
    try {
      response = await fetchImpl(`${normalizedBase}${path}`, {
        ...init,
        headers,
      });
    } catch (error) {
      const reason = error instanceof Error ? error.message : 'Network error';
      throw new ApiError({
        type: 'about:blank',
        title: 'Connection Failed',
        status: 0,
        detail: `Could not reach backend at ${normalizedBase}. ${reason}`,
        code: 'NETWORK_ERROR',
        errors: [],
      });
    }

    if (!response.ok) {
      let body: unknown = null;
      try {
        body = await response.json();
      } catch {
        body = null;
      }
      const problem = parseProblemDetails(
        body,
        response.status,
        response.statusText || 'Request failed',
      );
      throw new ApiError(problem);
    }

    return response;
  }

  return {
    baseUrl: normalizedBase,

    listBoards(query?: string): Promise<BoardSummary[]> {
      const params = new URLSearchParams();
      if (query && query.trim() !== '') {
        params.set('q', query.trim());
      }
      const suffix = params.toString() ? `?${params.toString()}` : '';
      return requestJson(`/boards${suffix}`, { method: 'GET' }, parseBoardList);
    },

    createBoard(payload: CreateBoardRequest): Promise<BoardDetail> {
      return requestJson(
        '/boards',
        { method: 'POST', body: JSON.stringify(payload) },
        parseBoardDetail,
      );
    },

    getBoard(boardId: string): Promise<BoardDetail> {
      return requestJson(
        `/boards/${encodeURIComponent(boardId)}`,
        { method: 'GET' },
        parseBoardDetail,
      );
    },

    updateBoard(boardId: string, payload: UpdateBoardRequest): Promise<Board> {
      return requestJson(
        `/boards/${encodeURIComponent(boardId)}`,
        { method: 'PATCH', body: JSON.stringify(payload) },
        parseBoard,
      );
    },

    deleteBoard(boardId: string): Promise<void> {
      return requestEmpty(`/boards/${encodeURIComponent(boardId)}`, { method: 'DELETE' });
    },

    createColumn(boardId: string, payload: CreateColumnRequest): Promise<Column> {
      return requestJson(
        `/boards/${encodeURIComponent(boardId)}/columns`,
        { method: 'POST', body: JSON.stringify(payload) },
        parseColumn,
      );
    },

    updateColumn(columnId: string, payload: UpdateColumnRequest): Promise<Column> {
      return requestJson(
        `/columns/${encodeURIComponent(columnId)}`,
        { method: 'PATCH', body: JSON.stringify(payload) },
        parseColumn,
      );
    },

    deleteColumn(columnId: string): Promise<void> {
      return requestEmpty(`/columns/${encodeURIComponent(columnId)}`, { method: 'DELETE' });
    },

    createCard(columnId: string, payload: CreateCardRequest): Promise<Card> {
      return requestJson(
        `/columns/${encodeURIComponent(columnId)}/cards`,
        { method: 'POST', body: JSON.stringify(payload) },
        parseCard,
      );
    },

    updateCard(cardId: string, payload: UpdateCardRequest): Promise<Card> {
      return requestJson(
        `/cards/${encodeURIComponent(cardId)}`,
        { method: 'PATCH', body: JSON.stringify(payload) },
        parseCard,
      );
    },

    moveCard(cardId: string, payload: MoveCardRequest): Promise<Card> {
      return requestJson(
        `/cards/${encodeURIComponent(cardId)}/move`,
        { method: 'POST', body: JSON.stringify(payload) },
        parseCard,
      );
    },

    deleteCard(cardId: string): Promise<void> {
      return requestEmpty(`/cards/${encodeURIComponent(cardId)}`, { method: 'DELETE' });
    },
  };
}

export const api = createApiClient();
