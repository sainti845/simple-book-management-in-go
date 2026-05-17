import { env } from "../config/env";
import type {
  Book,
  BookInput,
  BookListResponse,
  BookResponse,
  DeleteResponse,
} from "../types/book";

async function request<T>(
  path: string,
  options?: RequestInit,
): Promise<T> {
  const response = await fetch(`${env.apiUrl}${path}`, {
    headers: {
      Accept: "application/json",
      "Content-Type": "application/json",
      ...options?.headers,
    },
    ...options,
  });

  if (!response.ok) {
    let message = `Request failed (${response.status})`;
    try {
      const body = (await response.json()) as { detail?: string; title?: string };
      message = body.detail ?? body.title ?? message;
    } catch {
      // ignore parse errors
    }
    throw new Error(message);
  }

  if (response.status === 204) {
    return {} as T;
  }

  return (await response.json()) as T;
}

export async function fetchBooks(): Promise<BookListResponse> {
  return request<BookListResponse>("/books");
}

export async function fetchBook(id: string): Promise<BookResponse> {
  return request<BookResponse>(`/books/${id}`);
}

export async function createBook(input: BookInput): Promise<BookResponse> {
  return request<BookResponse>("/books", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function updateBook(
  id: string,
  input: BookInput,
): Promise<BookResponse> {
  return request<BookResponse>(`/books/${id}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export async function deleteBook(id: string): Promise<DeleteResponse> {
  return request<DeleteResponse>(`/books/${id}`, {
    method: "DELETE",
  });
}

export type { Book, BookInput };
