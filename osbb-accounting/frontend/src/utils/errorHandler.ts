/**
 * Error handling utilities for structured backend errors
 */

export interface ParsedError {
    code: string;
    message: string;
    details?: Record<string, string>;
}

/**
 * Parse error from backend into structured format
 */
export function parseError(error: unknown): ParsedError {
    const errorStr = String(error);

    // Check for validation error
    if (errorStr.includes('VALIDATION_ERROR:')) {
        return {
            code: 'VALIDATION_ERROR',
            message: errorStr.replace('VALIDATION_ERROR:', '').trim(),
        };
    }

    // Check for not found error
    if (errorStr.includes('NOT_FOUND:')) {
        return {
            code: 'NOT_FOUND',
            message: errorStr.replace('NOT_FOUND:', '').trim(),
        };
    }

    // Default to internal error
    return {
        code: 'INTERNAL_ERROR',
        message: errorStr,
    };
}

/**
 * Check if error is a validation error
 */
export function isValidationError(error: unknown): boolean {
    return String(error).includes('VALIDATION_ERROR:');
}

/**
 * Check if error is a not found error
 */
export function isNotFoundError(error: unknown): boolean {
    return String(error).includes('NOT_FOUND:');
}

/**
 * Get user-friendly error message
 * @param error - The error object from backend
 * @param defaultMsg - Default message if error cannot be parsed
 * @returns User-friendly error message
 */
export function getErrorMessage(error: unknown, defaultMsg: string = 'Виникла помилка'): string {
    const parsed = parseError(error);

    // Return the parsed message or default
    return parsed.message || defaultMsg;
}
