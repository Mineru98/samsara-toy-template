# Trello Clone Template (Go + Gin + Huma v2 + SQLite + React Vite)

교육과 시연을 위해 계층 경계와 OpenAPI 문서를 명확하게 구성한 로컬 칸반 보드 템플릿입니다. 로그인, 회원가입, JWT, 세션, 쿠키 인증은 의도적으로 제외했으며, 단일 로컬 워크스페이스 기준으로 동작합니다.

## 기술 스택

- 백엔드 (`apps/backend`): Go, Gin, Huma v2 (OpenAPI 3.1 및 Swagger UI), SQLite (`modernc.org/sqlite`, WAL 모드, 외래 키 캐스케이드 활성화)
- 프론트엔드 (`apps/frontend`): React 19, Vite, TypeScript (별도 상태 관리 라이브러리 없이 API 클라이언트와 UI 컴포넌트로 분리)

## 아키텍처와 의존성 방향

백엔드는 경량 DDD 계층과 Repository 패턴을 적용합니다. 모든 의존성은 안쪽 도메인 패키지를 향합니다.

```text
internal/interfaces/http  --->  internal/application  --->  internal/domain
                                                                   ^
                                      internal/infrastructure/sqlite
```

- `apps/backend/cmd/server/main.go`: 환경 변수 로드, SQLite 연결과 마이그레이션 초기화, 최초 실행용 멱등 샘플 시드, Repository와 Service 조립, Gin 엔진과 Huma API 마운트를 담당합니다.
- `apps/backend/internal/domain/`: `board`, `column`, `card` 엔티티와 브랜드 ID 타입, 불변식 검증(빈 제목 금지, 최대 길이 제한, 음수 위치 금지), Repository 인터페이스를 정의합니다. 외부 프레임워크와 데이터베이스 드라이버를 import하지 않습니다.
- `apps/backend/internal/application/`: 보드, 컬럼, 카드의 생성, 조회, 수정, 삭제, 이동 유스케이스와 입력/출력 DTO를 제공합니다. 도메인 오류를 전송 계층에 독립적인 `AppError` 종류(`validation`, `not_found`, `conflict`, `internal`)와 오류 코드로 매핑합니다.
- `apps/backend/internal/infrastructure/sqlite/`: SQLite WAL 설정, 자동 스키마 마이그레이션, 멱등 샘플 시드, 도메인 Repository 구현체, DB 행과 도메인 엔티티 간 매퍼를 제공합니다. 컬럼과 카드의 위치 재정렬 및 이동을 단일 트랜잭션으로 처리합니다.
- `apps/backend/internal/interfaces/http/`: Huma v2 오퍼레이션 등록, 요청과 응답 스키마, 필드 설명 및 예제, RFC 9457 Problem Details (`application/problem+json`) 오류 응답 구성을 담당합니다.
- `apps/frontend/src/api/`: 백엔드 REST 엔드포인트 호출 클라이언트와 경계 파싱 함수, `ApiError` 타입을 정의합니다.
- `apps/frontend/src/components/`: 헤더(`BoardHeader`), 보드 뷰(`BoardView`), 컬럼 목록(`ColumnCardList`), 카드(`CardItem`), 카드 생성 폼(`CreateCardForm`), 빈 워크스페이스 안내(`EmptyWorkspace`), 오류 및 저장 알림(`ToastBanner`) 컴포넌트를 제공합니다.

## 디렉터리 구조

```text
.
├── Makefile
├── README.md
├── scripts/
│   └── verify-api.sh
└── apps/
    ├── backend/
    │   ├── cmd/server/main.go
    │   └── internal/
    │       ├── domain/
    │       │   ├── board/
    │       │   ├── column/
    │       │   └── card/
    │       ├── application/
    │       ├── infrastructure/sqlite/
    │       └── interfaces/http/
    └── frontend/
        └── src/
            ├── api/
            ├── components/
            ├── App.tsx
            ├── main.tsx
            └── styles.css
```

## 실행 방법

### 사전 요구 사항

- Go 1.26 이상 (`apps/backend/go.mod` 기준)
- Node.js 20 이상 및 npm

### 백엔드 실행

백엔드는 최초 실행 시 `apps/backend/data/trello.db` 파일과 테이블을 자동으로 생성합니다. `SEED_DEMO=true`가 기본값이며, 처음 생성된 빈 데이터베이스에 `To Do`, `In Progress`, `Done` 3개 컬럼을 가진 샘플 보드 1개를 한 번만 시드합니다.

```bash
make backend
```

직접 실행하려면 아래 명령을 사용합니다.

```bash
cd apps/backend
go run ./cmd/server
```

빈 워크스페이스 상태로 시작하려면 `SEED_DEMO=false`를 지정합니다.

```bash
cd apps/backend
SEED_DEMO=false go run ./cmd/server
```

### 프론트엔드 실행

최초 1회 의존성을 설치한 뒤 Vite 개발 서버를 실행합니다.

```bash
cd apps/frontend
npm install
npm run dev
```

브라우저에서 [http://localhost:5173](http://localhost:5173) 에 접속합니다. 백엔드 주소를 변경하려면 `apps/frontend/.env` 파일에 `VITE_API_BASE_URL` 값을 설정합니다.

### 백엔드와 프론트엔드 동시 실행

```bash
make dev
```

## Swagger 및 OpenAPI 문서

백엔드를 실행하면 아래 주소에서 인터랙티브 문서와 OpenAPI 3.1 스펙을 확인할 수 있습니다.

- Swagger UI: `http://localhost:8080/docs`
- OpenAPI JSON: `http://localhost:8080/openapi.json`
- OpenAPI YAML: `http://localhost:8080/openapi.yaml`
- 헬스 체크: `http://localhost:8080/health`

모든 엔드포인트는 `summary`, `description`, 경로/쿼리/본문 스키마, 필드 설명, 요청/응답 예제, 성공 상태 코드(`200`, `201`, `204`), RFC 9457 Problem Details 기반 실패 응답(`400`, `404`, `409`, `500`)을 포함합니다.

## API 엔드포인트 요약

| 리소스 | 메서드 | 경로 | 성공 상태 | 주요 실패 상태 |
| --- | --- | --- | --- | --- |
| Boards | `GET` | `/boards` (`?q=`) | `200` | `400`, `500` |
| Boards | `POST` | `/boards` | `201` | `400`, `500` |
| Boards | `GET` | `/boards/{boardId}` | `200` | `400`, `404`, `500` |
| Boards | `PATCH` | `/boards/{boardId}` | `200` | `400`, `404`, `500` |
| Boards | `DELETE` | `/boards/{boardId}` | `204` | `400`, `404`, `500` |
| Columns | `POST` | `/boards/{boardId}/columns` | `201` | `400`, `404`, `409`, `500` |
| Columns | `PATCH` | `/columns/{columnId}` | `200` | `400`, `404`, `409`, `500` |
| Columns | `DELETE` | `/columns/{columnId}` | `204` | `400`, `404`, `500` |
| Cards | `POST` | `/columns/{columnId}/cards` | `201` | `400`, `404`, `500` |
| Cards | `PATCH` | `/cards/{cardId}` | `200` | `400`, `404`, `500` |
| Cards | `POST` | `/cards/{cardId}/move` | `200` | `400`, `404`, `409`, `500` |
| Cards | `DELETE` | `/cards/{cardId}` | `204` | `400`, `404`, `500` |

## curl CRUD 검증 시나리오

백엔드가 `http://localhost:8080`에서 실행 중인 상태에서 아래 명령을 순서대로 실행합니다. 자동화 스크립트로 한 번에 실행하려면 `make verify-api`를 사용합니다.

### 1. 보드, 컬럼, 카드 생성

```bash
export API_URL="http://localhost:8080"

BOARD_ID=$(curl -sS -X POST "$API_URL/boards" \
	-H "Content-Type: application/json" \
	-d '{"title":"Sprint 1","description":"Demo board created with curl"}' \
	| python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')

TODO_COL_ID=$(curl -sS -X POST "$API_URL/boards/$BOARD_ID/columns" \
	-H "Content-Type: application/json" \
	-d '{"title":"To Do"}' \
	| python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')

DOING_COL_ID=$(curl -sS -X POST "$API_URL/boards/$BOARD_ID/columns" \
	-H "Content-Type: application/json" \
	-d '{"title":"In Progress"}' \
	| python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')

CARD_ID=$(curl -sS -X POST "$API_URL/columns/$TODO_COL_ID/cards" \
	-H "Content-Type: application/json" \
	-d '{"title":"Write OpenAPI examples","description":"Include 400, 404, 409, and 500 Problem Details"}' \
	| python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')

echo "BOARD_ID=$BOARD_ID TODO_COL_ID=$TODO_COL_ID DOING_COL_ID=$DOING_COL_ID CARD_ID=$CARD_ID"
```

### 2. 보드 목록 및 상세 조회

```bash
curl -sS "$API_URL/boards?q=Sprint" | python3 -m json.tool
curl -sS "$API_URL/boards/$BOARD_ID" | python3 -m json.tool
```

### 3. 카드 이동 (`To Do` -> `In Progress`)

```bash
curl -sS -X POST "$API_URL/cards/$CARD_ID/move" \
	-H "Content-Type: application/json" \
	-d "{\"targetColumnId\":\"$DOING_COL_ID\",\"position\":0}" \
	| python3 -m json.tool
```

### 4. 카드, 컬럼, 보드 수정

```bash
curl -sS -X PATCH "$API_URL/cards/$CARD_ID" \
	-H "Content-Type: application/json" \
	-d '{"title":"Verify OpenAPI examples","description":"Checked with curl and Swagger UI"}' \
	| python3 -m json.tool

curl -sS -X PATCH "$API_URL/columns/$DOING_COL_ID" \
	-H "Content-Type: application/json" \
	-d '{"title":"Doing","position":0}' \
	| python3 -m json.tool

curl -sS -X PATCH "$API_URL/boards/$BOARD_ID" \
	-H "Content-Type: application/json" \
	-d '{"title":"Sprint 1 (Reviewed)"}' \
	| python3 -m json.tool
```

### 5. Problem Details 오류 응답 확인 (`400`, `404`, `409`)

```bash
curl -i -sS -X POST "$API_URL/boards" \
	-H "Content-Type: application/json" \
	-d '{"title":"   "}'

curl -i -sS "$API_URL/boards/missing-board"

curl -i -sS -X POST "$API_URL/boards/$BOARD_ID/columns" \
	-H "Content-Type: application/json" \
	-d '{"title":"to do"}'
```

### 6. 카드, 컬럼, 보드 삭제

```bash
curl -i -sS -X DELETE "$API_URL/cards/$CARD_ID"
curl -i -sS -X DELETE "$API_URL/columns/$TODO_COL_ID"
curl -i -sS -X DELETE "$API_URL/boards/$BOARD_ID"
```

## 테스트 및 검증 명령

```bash
make test
```

- `make test-backend`: `go vet ./...` 및 `go test -race ./...`를 실행합니다.
- `make test-frontend`: TypeScript 타입 검사, Vitest 단위 테스트, Vite 프로덕션 빌드를 실행합니다.
- `make verify-api`: 실행 중인 백엔드 서버를 대상으로 `scripts/verify-api.sh`의 전체 CRUD 및 오류 계약을 검증합니다.
