// RFC 9457 problem details, the body of every converted API error.
// Mirrors src/api/problem.go; the format is described in docs/api-errors.md.

export const ProblemContentType = 'application/problem+json';

export const ProblemTypeValidation = 'https://github.com/Minnowo/karopon/blob/main/docs/api-errors.md#validation-error';

export const ProblemTypeAlreadyExists = 'https://github.com/Minnowo/karopon/blob/main/docs/api-errors.md#already-exists';

// Values a problem code's message refers to by name.
export type ProblemParams = Record<string, string | number>;

export type FieldProblem = {
    // User-facing message for the field.
    detail: string;
    // JSON Pointer in URI fragment form into the request body, e.g. "#/portion".
    pointer: string;
    // Stable code (api_err_*) the UI shows its own text for; see ProblemText.
    code?: string;
    params?: ProblemParams;
};

export type Problem = {
    // Absent means "about:blank".
    type?: string;
    title: string;
    status: number;
    // User-facing message: what happened and what to do.
    detail?: string;
    code?: string;
    params?: ProblemParams;
    errors?: FieldProblem[];
};
