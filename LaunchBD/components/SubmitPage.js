"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { CheckCircle2, Send, Upload, X } from "lucide-react";
import {
  apiRequest,
  unwrapList,
  getCategoryId,
  getCategoryName,
} from "@/lib/api";

const initial = {
  name: "",
  website_url: "",
  tagline: "",
  description: "",
  logo_url: "",
  category_id: "",
  creator_name: "",
  social_link: "",
};

const MAX_IMAGE_SIZE = 5 * 1024 * 1024;
const ALLOWED_TYPES = ["image/jpeg", "image/png", "image/webp"];
const MIN_DESCRIPTION_LENGTH = 30;
const MAX_DESCRIPTION_LENGTH = 5000;

export default function SubmitPage() {
  const [form, setForm] = useState(initial);
  const [categories, setCategories] = useState([]);
  const [loading, setLoading] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState("");
  const [created, setCreated] = useState(null);
  const [image, setImage] = useState(null);
  const [preview, setPreview] = useState("");

  useEffect(() => {
    let active = true;

    apiRequest("/categories")
      .then(unwrapList)
      .then((data) => {
        if (active) {
          setCategories(data);
        }
      })
      .catch((e) => {
        if (active) {
          setError(e.message);
        }
      });

    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    return () => {
      if (preview.startsWith("blob:")) {
        URL.revokeObjectURL(preview);
      }
    };
  }, [preview]);

  function change(e) {
    setForm({ ...form, [e.target.name]: e.target.value });
  }

  function selectImage(e) {
    const file = e.target.files?.[0];
    setError("");

    if (!file) return;

    if (!ALLOWED_TYPES.includes(file.type)) {
      setError("Only JPEG, PNG and WebP images are allowed.");
      e.target.value = "";
      return;
    }

    if (file.size > MAX_IMAGE_SIZE) {
      setError("Image size must be 5 MB or smaller.");
      e.target.value = "";
      return;
    }

    if (preview.startsWith("blob:")) {
      URL.revokeObjectURL(preview);
    }

    setImage(file);
    setPreview(URL.createObjectURL(file));
    setForm((prev) => ({ ...prev, logo_url: "" }));
  }

  function removeImage() {
    if (preview.startsWith("blob:")) {
      URL.revokeObjectURL(preview);
    }

    setImage(null);
    setPreview("");
    setForm((prev) => ({ ...prev, logo_url: "" }));
  }

  async function submit(e) {
    e.preventDefault();
    setError("");

    if (form.description.trim().length < MIN_DESCRIPTION_LENGTH) {
      setError(
        `Description must contain at least ${MIN_DESCRIPTION_LENGTH} characters.`,
      );
      return;
    }

    if (form.description.length > MAX_DESCRIPTION_LENGTH) {
      setError(
        `Description cannot exceed ${MAX_DESCRIPTION_LENGTH} characters.`,
      );
      return;
    }

    setLoading(true);

    try {
      let imageURL = form.logo_url;

      if (image) {
        setUploading(true);

        const formData = new FormData();
        formData.append("image", image);

        const uploadResult = await apiRequest("/uploads/product-image", {
          method: "POST",
          body: formData,
        });

        imageURL = uploadResult?.data?.image_url;

        if (!imageURL) {
          throw new Error("Image upload did not return an image URL.");
        }

        setUploading(false);
      }

      const payload = {
        ...form,
        description: form.description.trim(),
        logo_url: imageURL,
        category_id: Number(form.category_id),
      };

      const result = await apiRequest("/products", {
        method: "POST",
        body: JSON.stringify(payload),
      });

      const product =
        result?.data?.product || result?.data || result?.product || result;

      setCreated(product);
      setForm(initial);
      setImage(null);
      setPreview("");
    } catch (e) {
      setError(e.message);
    } finally {
      setLoading(false);
      setUploading(false);
    }
  }

  return (
    <main className="container page-main">
      <div className="page-intro">
        <span className="eyebrow">Share with the community</span>
        <h1>Submit your product</h1>
        <p className="muted">
          Tell us what you have built. Your product will be publicly
          discoverable.
        </p>
      </div>

      {created ? (
        <div className="success-panel">
          <CheckCircle2 size={38} />
          <h2>Your product was submitted!</h2>
          <p>Thanks for sharing with the LaunchBD community.</p>

          {created.slug && (
            <Link className="btn btn-primary" href={`/product/${created.slug}`}>
              View your product
            </Link>
          )}

          <button
            className="btn btn-secondary"
            onClick={() => setCreated(null)}
          >
            Submit another product
          </button>
        </div>
      ) : (
        <form className="submit-form" onSubmit={submit}>
          <div className="form-heading">
            <h2>Product information</h2>
            <p>Fields marked with * are required.</p>
          </div>

          {error && <div className="alert-error">{error}</div>}

          <div className="form-grid">
            <label className="field full">
              <span>Product name *</span>
              <input
                name="name"
                value={form.name}
                onChange={change}
                required
                maxLength="120"
                placeholder="e.g. TaskFlow"
              />
            </label>

            <label className="field full">
              <span>Website URL *</span>
              <input
                name="website_url"
                type="url"
                value={form.website_url}
                onChange={change}
                required
                placeholder="https://example.com"
              />
            </label>

            <label className="field full">
              <span>Tagline *</span>
              <input
                name="tagline"
                value={form.tagline}
                onChange={change}
                required
                maxLength="180"
                placeholder="A short description of your product"
              />
            </label>

            <label className="field full">
              <span>Description *</span>
              <textarea
                name="description"
                value={form.description}
                onChange={change}
                required
                minLength={MIN_DESCRIPTION_LENGTH}
                maxLength={MAX_DESCRIPTION_LENGTH}
                rows="5"
                placeholder="What does your product do? Who is it for?"
              />

              <small className="muted">
                Minimum 30 characters. Maximum 5,000 characters.{" "}
                {form.description.length}/{MAX_DESCRIPTION_LENGTH}
              </small>
            </label>

            <label className="field">
              <span>Category *</span>
              <select
                name="category_id"
                value={form.category_id}
                onChange={change}
                required
              >
                <option value="">Choose a category</option>
                {categories.map((c, i) => (
                  <option key={getCategoryId(c) ?? i} value={getCategoryId(c)}>
                    {getCategoryName(c)}
                  </option>
                ))}
              </select>
            </label>

            <div className="field">
              <span>Product logo (Optional)</span>

              <label
                className="btn btn-secondary"
                style={{ cursor: "pointer" }}
              >
                <Upload size={16} />
                Choose image
                <input
                  type="file"
                  accept="image/jpeg,image/png,image/webp"
                  onChange={selectImage}
                  hidden
                />
              </label>

              <small className="muted">JPEG, PNG or WebP. Maximum 5 MB.</small>

              {preview && (
                <div style={{ position: "relative", marginTop: "12px" }}>
                  <img
                    src={preview}
                    alt="Product logo preview"
                    style={{
                      width: "150px",
                      height: "150px",
                      objectFit: "contain",
                      objectPosition: "center",
                      padding: "10px",
                      borderRadius: "14px",
                      border: "1px solid #ddd",
                      background: "#fff",
                    }}
                  />

                  <button
                    type="button"
                    onClick={removeImage}
                    aria-label="Remove image"
                    className="btn btn-secondary"
                    style={{ marginLeft: "8px" }}
                  >
                    <X size={16} />
                  </button>
                </div>
              )}
            </div>

            <label className="field">
              <span>Your name *</span>
              <input
                name="creator_name"
                value={form.creator_name}
                onChange={change}
                required
                maxLength="100"
                placeholder="Creator name"
              />
            </label>

            <label className="field">
              <span>Social Profile URL (Optional)</span>
              <input
                name="social_link"
                type="url"
                value={form.social_link}
                onChange={change}
                placeholder="LinkedIn or GitHub profile URL"
              />
              <small className="muted">
                Add your LinkedIn or GitHub profile link.
              </small>
            </label>
          </div>

          <div className="form-actions">
            <p>
              Your submission is public. Please check your details before
              submitting.
            </p>

            <button className="btn btn-primary" disabled={loading}>
              {uploading ? (
                "Uploading image..."
              ) : loading ? (
                "Submitting..."
              ) : (
                <>
                  Submit product <Send size={16} />
                </>
              )}
            </button>
          </div>
        </form>
      )}
    </main>
  );
}
