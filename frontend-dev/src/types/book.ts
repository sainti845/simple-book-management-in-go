export type Book = {
  id: string;
  title: string;
  author: string;
  isbn?: string;
  genre?: string;
  publishedYear?: number;
  createdAt: string;
  updatedAt: string;
};

export type BookInput = {
  title: string;
  author: string;
  isbn?: string;
  genre?: string;
  publishedYear?: number;
};

export type BookListResponse = {
  books: Book[];
  total: number;
};

export type BookResponse = {
  book: Book;
};

export type DeleteResponse = {
  message: string;
};
