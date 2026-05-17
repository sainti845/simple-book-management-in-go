import type { Book } from "../types/book";
import { formatDate } from "../utils/formatDate";

type BookItemProps = {
  book: Book;
  onEdit: (book: Book) => void;
  onDelete: (book: Book) => void;
  deletingId: string | null;
};

export function BookItem({ book, onEdit, onDelete, deletingId }: BookItemProps) {
  const isDeleting = deletingId === book.id;

  return (
    <article className="book-card">
      <div className="book-card__header">
        <h3>{book.title}</h3>
        <span className="book-card__badge">{book.genre || "General"}</span>
      </div>
      <p className="book-card__author">by {book.author}</p>
      {book.isbn && <p className="book-card__meta">ISBN: {book.isbn}</p>}
      {book.publishedYear ? (
        <p className="book-card__meta">Published: {book.publishedYear}</p>
      ) : null}
      <p className="book-card__dates">
        Added {formatDate(book.createdAt)} · Updated {formatDate(book.updatedAt)}
      </p>
      <div className="book-card__actions">
        <button
          type="button"
          className="btn btn-ghost btn-sm"
          onClick={() => onEdit(book)}
          disabled={isDeleting}
        >
          Edit
        </button>
        <button
          type="button"
          className="btn btn-danger btn-sm"
          onClick={() => onDelete(book)}
          disabled={isDeleting}
        >
          {isDeleting ? "Deleting…" : "Delete"}
        </button>
      </div>
    </article>
  );
}
