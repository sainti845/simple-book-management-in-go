import type { Book } from "../types/book";
import { BookItem } from "./BookItem";

type BookListProps = {
  books: Book[];
  onEdit: (book: Book) => void;
  onDelete: (book: Book) => void;
  deletingId: string | null;
};

export function BookList({ books, onEdit, onDelete, deletingId }: BookListProps) {
  if (books.length === 0) {
    return (
      <div className="empty-state">
        <p>No books yet.</p>
        <p className="empty-state__hint">Add your first book using the form.</p>
      </div>
    );
  }

  return (
    <div className="book-list">
      {books.map((book) => (
        <BookItem
          key={book.id}
          book={book}
          onEdit={onEdit}
          onDelete={onDelete}
          deletingId={deletingId}
        />
      ))}
    </div>
  );
}
