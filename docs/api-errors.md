# API errors

Failed API requests answer with an RFC 9457 problem details body
(https://www.rfc-editor.org/rfc/rfc9457),
media type `application/problem+json`. Built by `src/api/problem.go`;
read by `ApiError` in `src/ui/src/api/api.ts`.

| Member   | Meaning                                                                     |
|----------|-----------------------------------------------------------------------------|
| `type`   | Problem type URI. Absent means `about:blank`: nothing beyond the status     |
| `title`  | Short summary of the type; for `about:blank`, the HTTP status phrase        |
| `status` | The HTTP status code                                                        |
| `detail` | Message for the user: what happened and what to do. Never internal errors   |
| `code`   | Stable `api_err_*` code for the situation; see `docs/api-error-codes.md`    |
| `params` | Optional object of values the code's message needs, such as `{"max": 20}`   |
| `errors` | Only on the types below: one entry per field that needs fixing              |

`detail` is always English. Clients that show their own text, such as the
web UI in other languages, look up `code` and fill in `params` by name;
they fall back to `detail` for a code they do not know. A code keeps its
meaning once shipped; a new situation gets a new code.

Messages say what to do in plain words ("Portion must be more than 0."),
without blame words ("invalid") or symbols (`<=`). Internal errors go to the
server log, never into `detail`.

## validation-error

Type URI:
`https://github.com/Minnowo/karopon/blob/main/docs/api-errors.md#validation-error`

Status 422. The request was well formed, but some fields need changing.
`errors` lists every such field at once, so the user can fix them together.
Each entry has:

- `pointer`: a JSON Pointer in URI fragment form into the request body,
  such as `#/portion`.
- `detail`: the message to show next to that field.
- `code` and `params`: as for the problem, for that field.

```
HTTP/1.1 422 Unprocessable Content
Content-Type: application/problem+json

{
  "type": "https://github.com/Minnowo/karopon/blob/main/docs/api-errors.md#validation-error",
  "title": "Some values need to be changed.",
  "status": 422,
  "detail": "Check the highlighted fields and try again.",
  "code": "api_err_validation",
  "errors": [
    {"detail": "Enter a name for the food.", "pointer": "#/name", "code": "api_err_food_name_required"},
    {"detail": "Portion must be more than 0.", "pointer": "#/portion", "code": "api_err_food_portion_not_positive"}
  ]
}
```

## already-exists

Type URI:
`https://github.com/Minnowo/karopon/blob/main/docs/api-errors.md#already-exists`

Status 409. The create or update would duplicate something the user
already has (a unique constraint in the database). `errors` has one entry,
shaped like a validation error, pointing at the field to change; `detail`,
`code` and `params` repeat that entry's.

```
HTTP/1.1 409 Conflict
Content-Type: application/problem+json

{
  "type": "https://github.com/Minnowo/karopon/blob/main/docs/api-errors.md#already-exists",
  "title": "This already exists.",
  "status": 409,
  "detail": "You already have Rice measured in g. Change the name or the unit.",
  "code": "api_err_food_already_exists",
  "params": {"name": "Rice", "unit": "g"},
  "errors": [
    {
      "detail": "You already have Rice measured in g. Change the name or the unit.",
      "pointer": "#/name",
      "code": "api_err_food_already_exists",
      "params": {"name": "Rice", "unit": "g"}
    }
  ]
}
```

## Other errors

Any other failure (malformed body 400, not logged in 401, rate limited 429,
server failure 500, ...) uses
`about:blank` with a `detail` for the user:

```
HTTP/1.1 500 Internal Server Error
Content-Type: application/problem+json

{
  "title": "Internal Server Error",
  "status": 500,
  "detail": "The food could not be saved. Try again.",
  "code": "api_err_food_save_failed"
}
```

This covers every failure, including the 401 from the auth middleware
(`RequireAuth`), the 429 from the rate limiter and the 500 from panic
recovery.
