import { ApiError } from '../api/types';

const ERROR_MESSAGES_BY_CODE: Readonly<Record<string, string>> = {
  NETWORK_ERROR: '서버에 연결할 수 없습니다. 네트워크 상태를 확인한 뒤 다시 시도해 주세요.',
  TITLE_REQUIRED: '제목을 입력해 주세요.',
  TITLE_TOO_LONG: '제목이 너무 깁니다. 글자 수를 줄여 주세요.',
  DESCRIPTION_TOO_LONG: '설명이 너무 깁니다. 글자 수를 줄여 주세요.',
  INVALID_POSITION: '올바르지 않은 위치 정보입니다.',
  INVALID_ID: '올바르지 않은 요청입니다.',
  EMPTY_PATCH: '변경할 내용이 없습니다.',
  COLUMN_TITLE_CONFLICT: '같은 이름의 컬럼이 이미 이 보드에 있습니다.',
  CROSS_BOARD_MOVE: '카드는 같은 보드 안의 컬럼으로만 이동할 수 있습니다.',
  BOARD_NOT_FOUND: '보드를 찾을 수 없습니다. 화면을 새로고침해 주세요.',
  COLUMN_NOT_FOUND: '컬럼을 찾을 수 없습니다. 화면을 새로고침해 주세요.',
  CARD_NOT_FOUND: '카드를 찾을 수 없습니다. 화면을 새로고침해 주세요.',
  RESOURCE_NOT_FOUND: '요청한 항목을 찾을 수 없습니다.',
  VALIDATION_ERROR: '입력값을 다시 확인해 주세요.',
  CONFLICT: '이미 존재하거나 처리할 수 없는 요청입니다.',
  INTERNAL_ERROR: '일시적인 오류가 발생했습니다. 잠시 후 다시 시도해 주세요.',
};

export function formatErrorDetail(error: unknown): string {
  if (error instanceof ApiError) {
    const mapped = ERROR_MESSAGES_BY_CODE[error.code];
    if (mapped) {
      return mapped;
    }
    if (error.status === 400) {
      return ERROR_MESSAGES_BY_CODE.VALIDATION_ERROR!;
    }
    if (error.status === 404) {
      return ERROR_MESSAGES_BY_CODE.RESOURCE_NOT_FOUND!;
    }
    if (error.status === 409) {
      return ERROR_MESSAGES_BY_CODE.CONFLICT!;
    }
    if (error.status >= 500) {
      return ERROR_MESSAGES_BY_CODE.INTERNAL_ERROR!;
    }
  }
  return '요청을 처리하는 중 문제가 발생했습니다. 잠시 후 다시 시도해 주세요.';
}
