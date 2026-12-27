"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ArrowUp, Trophy, ChevronLeft, ChevronRight } from "lucide-react";

import {
  apiRequest,
  unwrapList,
  paginationInfo,
  getProductName,
  getProductSlug,
  getProductVotes,
  getProductLogo,
  initials,
} from "@/lib/api";

import EmptyState from "@/components/EmptyState";

const PAGE_SIZE = 15;

export default function LeaderboardPage() {
  const [products, setProducts] = useState([]);
  const [page, setPage] = useState(1);

  const [pagination, setPagination] = useState({
    total: 0,
    totalPages: 1,
    limit: PAGE_SIZE,
  });

  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;

    setLoading(true);
    setError("");

    apiRequest(`/leaderboard?page=${page}&limit=${PAGE_SIZE}`)
      .then((data) => {
        if (!active) return;

        const list = unwrapList(data);

        setProducts(list);
        setPagination(paginationInfo(data, page, PAGE_SIZE, list.length));
      })
      .catch((e) => {
        if (!active) return;

        setError(e.message);
        setProducts([]);
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [page]);

  return (
    <main className="container page-main">
      <div className="page-intro">
        <span className="eyebrow">Community favorites</span>

        <h1>
          <Trophy className="title-icon" /> Leaderboard
        </h1>

        <p className="muted">
          The products earning the most upvotes from the community.
        </p>
      </div>

      <div className="leaderboard-results">
        {loading
          ? "Loading leaderboard..."
          : `${pagination.total || products.length} ranked products`}
      </div>

      {error ? (
        <EmptyState title="Unable to load leaderboard" message={error} />
      ) : loading ? (
        <div className="loading-state">Loading leaderboard...</div>
      ) : products.length ? (
        <div className="leaderboard-grid">
          {products.map((p, i) => {
            const logo = getProductLogo(p);
            const rank = (page - 1) * PAGE_SIZE + i + 1;

            return (
              <article
                className="leaderboard-product-card"
                key={p.id ?? p.slug ?? i}
              >
                <div className="leaderboard-card-top">
                  <span
                    className={`leader-rank ${rank <= 3 ? "top-rank" : ""}`}
                  >
                    #{String(rank).padStart(2, "0")}
                  </span>

                  <span className="leader-votes">
                    <ArrowUp size={16} />
                    {getProductVotes(p)} Upvotes
                  </span>
                </div>

                <Link
                  className="leaderboard-product-main"
                  href={`/product/${encodeURIComponent(getProductSlug(p))}`}
                >
                  <div className="leaderboard-product-logo">
                    {logo ? (
                      <img src={logo} alt={`${getProductName(p)} logo`} />
                    ) : (
                      initials(getProductName(p))
                    )}
                  </div>

                  <div className="leaderboard-product-info">
                    <h3>{getProductName(p)}</h3>
                    <p>{p.tagline || "Discover this product"}</p>
                  </div>
                </Link>

                <div className="leaderboard-card-bottom">
                  <Link
                    href={`/product/${encodeURIComponent(getProductSlug(p))}`}
                    className="leaderboard-view-link"
                  >
                    View Product <ChevronRight size={16} />
                  </Link>
                </div>
              </article>
            );
          })}
        </div>
      ) : (
        <EmptyState
          title="No rankings yet"
          message="Products will appear here as the community votes."
        />
      )}

      {pagination.totalPages > 1 && (
        <div className="pagination">
          <button disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
            <ChevronLeft size={17} /> Previous
          </button>

          <span>
            Page {page} of {pagination.totalPages}
          </span>

          <button
            disabled={page >= pagination.totalPages}
            onClick={() => setPage((p) => p + 1)}
          >
            Next <ChevronRight size={17} />
          </button>
        </div>
      )}
    </main>
  );
}
