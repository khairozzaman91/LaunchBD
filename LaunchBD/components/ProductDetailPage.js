"use client";
import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import {
  ArrowUp,
  ExternalLink,
  Globe,
  ArrowLeft,
  CheckCircle2,
} from "lucide-react";
import {
  apiRequest,
  unwrapOne,
  getProductName,
  getProductTagline,
  getProductDescription,
  getProductLogo,
  getProductVotes,
  getVoterId,
  initials,
} from "@/lib/api";
import EmptyState from "@/components/EmptyState";

export default function ProductDetailPage() {
  const params = useParams();
  const slug = decodeURIComponent(params.slug || "");
  const [product, setProduct] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [voting, setVoting] = useState(false);
  const [notice, setNotice] = useState("");
  useEffect(() => {
    apiRequest(`/products/${encodeURIComponent(slug)}`)
      .then(unwrapOne)
      .then(setProduct)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [slug]);
  async function vote() {
    if (!product) return;
    setVoting(true);
    setNotice("");
    try {
      const id = product.id ?? product.product_id;
      await apiRequest(`/products/${id}/votes`, {
        method: "POST",
        body: JSON.stringify({ voter_id: getVoterId() }),
      });
      setProduct((p) => ({ ...p, vote_count: getProductVotes(p) + 1 }));
      setNotice("Thanks for your vote!");
    } catch (e) {
      setNotice(
        e.status === 409
          ? "You have already voted for this product."
          : e.message,
      );
    } finally {
      setVoting(false);
    }
  }
  if (loading)
    return (
      <main className="container page-main">
        <div className="loading-state">Loading product…</div>
      </main>
    );
  if (error || !product)
    return (
      <main className="container page-main">
        <EmptyState
          title="Product not found"
          message={error || "This product may have been removed."}
        />
        <Link href="/explore" className="btn btn-secondary back-link">
          <ArrowLeft size={16} /> Back to explore
        </Link>
      </main>
    );
  const logo = getProductLogo(product);
  const category =
    product.category?.name ||
    product.category_name ||
    (typeof product.category === "string" ? product.category : "Product");
  return (
    <main className="container page-main detail-main">
      <Link href="/explore" className="back-link">
        <ArrowLeft size={16} /> Back to explore
      </Link>
      <article className="detail-card">
        <div className="detail-top">
          <div className="detail-logo">
            {logo ? (
              <img src={logo} alt={`${getProductName(product)} logo`} />
            ) : (
              initials(getProductName(product))
            )}
          </div>
          <div className="detail-title">
            <span className="category-pill">{category}</span>
            <h1>{getProductName(product)}</h1>
            <p>{getProductTagline(product)}</p>
          </div>
          <div className="detail-vote">
            <button className="vote-button" onClick={vote} disabled={voting}>
              <ArrowUp size={19} />
              {voting ? "Voting…" : "Upvote"}
            </button>
            <span>{getProductVotes(product)} votes</span>
          </div>
        </div>
        <div className="detail-divider" />
        <section className="detail-description">
          <h2>About this product</h2>
          <p>
            {getProductDescription(product) ||
              "No description has been added yet."}
          </p>
        </section>
        <div className="detail-meta">
          <div>
            <span>Created by</span>
            <strong>{product.creator_name || "LaunchBD maker"}</strong>
          </div>
          <div>
            <span>Category</span>
            <strong>{category}</strong>
          </div>
        </div>
        {notice && (
          <div
            className={
              notice === "Thanks for your vote!"
                ? "alert-success"
                : "alert-info"
            }
          >
            {notice === "Thanks for your vote!" ? (
              <CheckCircle2 size={16} />
            ) : null}
            {notice}
          </div>
        )}
        {product.website_url && (
          <a
            className="btn btn-primary visit-button"
            href={product.website_url}
            target="_blank"
            rel="noopener noreferrer"
          >
            Visit website <ExternalLink size={16} />
          </a>
        )}
        {product.social_link && (
          <a
            className="social-link"
            href={product.social_link}
            target="_blank"
            rel="noopener noreferrer"
          >
            <Globe size={15} /> Creator profile
          </a>
        )}
      </article>
    </main>
  );
}
