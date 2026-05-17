import { useEffect, useState, type FormEvent } from "react";
import type { Book, BookInput } from "../types/book";

type BookFormProps = {
  initialBook?: Book | null;
  onSubmit: (input: BookInput) => Promise<void>;
  onCancel?: () => void;
  submitLabel: string;
};

const emptyForm: BookInput = {
  title: "",
  author: "",
  isbn: "",
  genre: "",
  publishedYear: undefined,
};

export function BookForm({
  initialBook,
  onSubmit,
  onCancel,
  submitLabel,
}: BookFormProps) {
  const [form, setForm] = useState<BookInput>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (initialBook) {
      setForm({
        title: initialBook.title,
        author: initialBook.author,
        isbn: initialBook.isbn ?? "",
        genre: initialBook.genre ?? "",
        publishedYear: initialBook.publishedYear,
      });
    } else {
      setForm(emptyForm);
    }
    setError(null);
  }, [initialBook]);

  const handleChange = (
    field: keyof BookInput,
    value: string | number | undefined,
  ) => {
    setForm((prev) => ({ ...prev, [field]: value }));
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);
    setError(null);

    const payload: BookInput = {
      title: form.title.trim(),
      author: form.author.trim(),
      isbn: form.isbn?.trim() || undefined,
      genre: form.genre?.trim() || undefined,
      publishedYear: form.publishedYear
        ? Number(form.publishedYear)
        : undefined,
    };

    try {
      await onSubmit(payload);
      if (!initialBook) {
        setForm(emptyForm);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save book");
    } finally {
      setSaving(false);
    }
  };

  return (
    <form className="book-form" onSubmit={handleSubmit}>
      <h2>{initialBook ? "Edit book" : "Add new book"}</h2>

      {error && <p className="form-error">{error}</p>}

      <label>
        Title <span className="required">*</span>
        <input
          value={form.title}
          onChange={(e) => handleChange("title", e.target.value)}
          placeholder="e.g. Atomic Habits"
          required
        />
      </label>

      <label>
        Author <span className="required">*</span>
        <input
          value={form.author}
          onChange={(e) => handleChange("author", e.target.value)}
          placeholder="e.g. James Clear"
          required
        />
      </label>

      <label>
        ISBN
        <input
          value={form.isbn ?? ""}
          onChange={(e) => handleChange("isbn", e.target.value)}
          placeholder="Optional"
        />
      </label>

      <label>
        Genre
        <input
          value={form.genre ?? ""}
          onChange={(e) => handleChange("genre", e.target.value)}
          placeholder="Optional"
        />
      </label>

      <label>
        Published year
        <input
          type="number"
          min={1000}
          max={2100}
          value={form.publishedYear ?? ""}
          onChange={(e) =>
            handleChange(
              "publishedYear",
              e.target.value ? Number(e.target.value) : undefined,
            )
          }
          placeholder="e.g. 2018"
        />
      </label>

      <div className="form-actions">
        <button type="submit" className="btn btn-primary" disabled={saving}>
          {saving ? "Saving…" : submitLabel}
        </button>
        {onCancel && (
          <button
            type="button"
            className="btn btn-ghost"
            onClick={onCancel}
            disabled={saving}
          >
            Cancel
          </button>
        )}
      </div>
    </form>
  );
}
