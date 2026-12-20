import { describe, expect, it } from 'vitest';
import { ApiError } from '../api/types';
import { formatErrorDetail } from './errorMessages';

describe('formatErrorDetail', () => {
  it('maps known backend error codes to Korean messages', () => {
    const error = new ApiError({
      type: 'https://errors.samsara-toy.local/column-title-conflict',
      title: 'Conflict',
      status: 409,
      detail: 'column with title "할 일" already exists in this board',
      code: 'COLUMN_TITLE_CONFLICT',
      errors: [],
    });

    expect(formatErrorDetail(error)).toBe('같은 이름의 컬럼이 이미 이 보드에 있습니다.');
  });

  it('falls back by HTTP status for unmapped ApiError codes', () => {
    const error = new ApiError({
      type: 'about:blank',
      title: 'Bad Request',
      status: 400,
      detail: 'raw english detail',
      code: 'UNKNOWN_BAD_REQUEST',
      errors: [],
    });

    expect(formatErrorDetail(error)).toBe('입력값을 다시 확인해 주세요.');
  });

  it('returns a generic Korean message for unexpected non-API errors', () => {
    expect(formatErrorDetail(new Error('Failed to fetch'))).toBe(
      '요청을 처리하는 중 문제가 발생했습니다. 잠시 후 다시 시도해 주세요.',
    );
  });
});
