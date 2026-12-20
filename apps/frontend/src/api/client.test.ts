import { describe, expect, it } from 'vitest';
import { createApiClient, type FetchLike } from './client';
import { ApiError } from './types';

function jsonResponse(body: unknown, status = 200, contentType = 'application/json'): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': contentType },
  });
}

describe('KanbanApiClient', () => {
  it('parses board list and encodes search query parameter', async () => {
    let requestedUrl = '';
    const stubFetch: FetchLike = async (input) => {
      requestedUrl = String(input);
      return jsonResponse({
        items: [
          {
            id: 'b-1',
            title: 'Roadmap',
            description: 'Q1 plan',
            columnCount: 3,
            cardCount: 2,
            createdAt: '2026-12-20T09:00:00Z',
            updatedAt: '2026-12-20T09:00:00Z',
          },
        ],
      });
    };

    const client = createApiClient('http://localhost:8080/', stubFetch);
    const boards = await client.listBoards('Roadmap');

    expect(requestedUrl).toBe('http://localhost:8080/boards?q=Roadmap');
    expect(boards).toHaveLength(1);
    expect(boards[0]?.title).toBe('Roadmap');
    expect(boards[0]?.columnCount).toBe(3);
  });

  it('extracts RFC 9457 Problem Details into ApiError', async () => {
    const stubFetch: FetchLike = async () =>
      jsonResponse(
        {
          type: 'https://errors.samsara-toy.local/column-title-conflict',
          title: 'Conflict',
          status: 409,
          detail: 'column with title "To Do" already exists in this board',
          code: 'COLUMN_TITLE_CONFLICT',
          errors: [
            {
              location: 'body.title',
              message: 'column with title "To Do" already exists in this board',
            },
          ],
        },
        409,
        'application/problem+json',
      );

    const client = createApiClient('http://localhost:8080', stubFetch);

    await expect(client.createColumn('b-1', { title: 'To Do' })).rejects.toMatchObject({
      name: 'ApiError',
      status: 409,
      code: 'COLUMN_TITLE_CONFLICT',
      errors: [{ location: 'body.title' }],
    });
  });

  it('handles 204 No Content delete responses cleanly', async () => {
    const stubFetch: FetchLike = async () => new Response(null, { status: 204 });
    const client = createApiClient('http://localhost:8080', stubFetch);

    await expect(client.deleteCard('c-1')).resolves.toBeUndefined();
  });

  it('wraps network failures as ApiError with NETWORK_ERROR code', async () => {
    const stubFetch: FetchLike = async () => {
      throw new TypeError('Failed to fetch');
    };
    const client = createApiClient('http://localhost:8080', stubFetch);

    try {
      await client.listBoards();
      expect.unreachable('expected network call to fail');
    } catch (error) {
      expect(error).toBeInstanceOf(ApiError);
      if (error instanceof ApiError) {
        expect(error.code).toBe('NETWORK_ERROR');
      }
    }
  });
});
