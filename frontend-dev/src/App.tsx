import { useCallback, useEffect, useState } from "react";
import {
  createBook,
  deleteBook,
  fetchBooks,
  updateBook,
} from "./api/booksApi";
import { BookForm } from "./components/BookForm";
import { BookList } from "./components/BookList";
import { env } from "./config/env";
import type { Book, BookInput } from "./types/book";
import "./App.css";

export default function App() {
  const [books, setBooks] = useState<Book[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [editingBook, setEditingBook] = useState<Book | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);

  const loadBooks = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await fetchBooks();
      setBooks(data.books ?? []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load books");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadBooks();
  }, [loadBooks]);

  const handleCreate = async (input: BookInput) => {
    await createBook(input);
    await loadBooks();
  };

  const handleUpdate = async (input: BookInput) => {
    if (!editingBook) return;
    await updateBook(editingBook.id, input);
    setEditingBook(null);
    await loadBooks();
  };

  const handleDelete = async (book: Book) => {
    const confirmed = window.confirm(`Delete "${book.title}"?`);
    if (!confirmed) return;

    setDeletingId(book.id);
    setError(null);
    try {
      await deleteBook(book.id);
      if (editingBook?.id === book.id) {
        setEditingBook(null);
      }
      await loadBooks();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete book");
    } finally {
      setDeletingId(null);
    }
  };

  return (
    <div className="app">
      <header className="app-header">
        <div>
          <p className="eyebrow">Phase 3 · Frontend Dev</p>
          <h1>Book Management</h1>
          <p className="subtitle">
            Full-stack CRUD — React UI + Huma API (in-memory)
          </p>
        </div>
        <div className="api-pill">API: {env.apiUrl}</div>
      </header>

      {error && (
        <div className="banner banner-error" role="alert">
          {error}
          <button type="button" className="btn btn-ghost btn-sm" onClick={loadBooks}>
            Retry
          </button>
        </div>
      )}

      <main className="layout">
        <section className="panel panel-form">
          <BookForm
            key={editingBook?.id ?? "new"}
            initialBook={editingBook}
            onSubmit={editingBook ? handleUpdate : handleCreate}
            onCancel={editingBook ? () => setEditingBook(null) : undefined}
            submitLabel={editingBook ? "Update book" : "Add book"}
          />
        </section>

        <section className="panel panel-list">
          <div className="panel-list__header">
            <h2>Your library</h2>
            <span className="count-badge">{books.length} books</span>
          </div>

          {loading ? (
            <p className="loading">Loading books…</p>
          ) : (
            <BookList
              books={books}
              onEdit={setEditingBook}
              onDelete={handleDelete}
              deletingId={deletingId}
            />
          )}
        </section>
      </main>
    </div>
  );
}
