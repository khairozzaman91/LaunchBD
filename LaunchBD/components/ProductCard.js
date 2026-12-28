"use client";

import Link from "next/link";
import { ArrowUp, ExternalLink, Package } from "lucide-react";
import {
  getProductName,
  getProductSlug,
  getProductTagline,
  getProductLogo,
  getProductVotes,
  getCategoryName,
  initials,
} from "@/lib/api";

export default function ProductCard({ product }) {
  const slug = getProductSlug(product);
  const logo = getProductLogo(product);

  const category =
    product?.category?.name ||
    product?.category_name ||
    (typeof product?.category === "string" ? product.category : "");

  return (
    <article className="product-card">
      <div className="product-card-top">
        <div className="product-logo">
          {logo ? (
            <img
              src={logo}
              alt=""
              loading="lazy"
              decoding="async"
              onError={(e) => {
                e.currentTarget.style.display = "none";
              }}
            />
          ) : (
            <span>{initials(getProductName(product))}</span>
          )}
        </div>

        <div className="product-card-heading">
          <Link
            href={`/product/${encodeURIComponent(slug)}`}
            className="product-name"
          >
            {getProductName(product)}
          </Link>

          <span className="product-category">{category || "Product"}</span>
        </div>

        <span className="product-card-spark">✦</span>
      </div>

      <p className="product-tagline">
        {getProductTagline(product) || "Discover what this product can do."}
      </p>

      <div className="product-card-bottom">
        <Link
          href={`/product/${encodeURIComponent(slug)}`}
          className="card-details"
        >
          View details <ExternalLink size={13} />
        </Link>

        <span className="vote-count">
          <ArrowUp size={14} />
          {getProductVotes(product)}
        </span>
      </div>
    </article>
  );
}
