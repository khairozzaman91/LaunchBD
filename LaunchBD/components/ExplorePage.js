"use client";

import { useEffect, useState } from "react";
import { Search, X, ChevronLeft, ChevronRight } from "lucide-react";
import { useSearchParams } from "next/navigation";

import {
  apiRequest,
  unwrapList,
  paginationInfo,
  getCategoryId,
  getCategoryName,
} from "@/lib/api";

import ProductCard from "@/components/ProductCard";
import EmptyState from "@/components/EmptyState";

const PAGE_SIZE = 15;

export default function ExplorePage() {
  const params = useSearchParams();

  const [term, setTerm] = useState(params.get("q") || "");
  const [category, setCategory] = useState(params.get("category_id") || "");
  const [sort, setSort] = useState(params.get("sort") || "popular");

  const [categories, setCategories] = useState([]);
  const [products, setProducts] = useState([]);
  const [page, setPage] = useState(1);

  const [pagination, setPagination] = useState({
    total: 0,
    totalPages: 1,
    limit: PAGE_SIZE,
  });

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  // Load categories
  useEffect(() => {
    let active = true;

    apiRequest("/categories")
      .then(unwrapList)
      .then((data) => {
        if (active) {
          setCategories(data);
        }
      })
      .catch(() => {});

    return () => {
      active = false;
    };
  }, []);

  // Load and filter products
  useEffect(() => {
    let active = true;

    setLoading(true);
    setError("");

    const query = new URLSearchParams({
      page: String(page),
      limit: String(PAGE_SIZE),
      sort,
    });

    if (category) {
      query.set("category_id", category);
    }

    const searchTerm = term.trim();

    const path =
      searchTerm.length >= 2
        ? `/products/search?q=${encodeURIComponent(searchTerm)}&${query}`
        : `/products?${query}`;

    apiRequest(path)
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
        if (active) {
          setLoading(false);
        }
      });

    return () => {
      active = false;
    };
  }, [term, category, sort, page]);

  return (
    <main className="container page-main">
      <div className="page-intro">
        <span className="eyebrow">Explore the directory</span>
        <h1>Discover products</h1>
        <p className="muted">
          Find tools, ideas and products worth knowing about.
        </p>
      </div>

      <section className="filter-panel">
        <label className="search-box">
          <Search size={19} />

          <input
            value={term}
            onChange={(e) => {
              setTerm(e.target.value);
              setPage(1);
            }}
            placeholder="Search products..."
            aria-label="Search products"
          />

          {term && (
            <button
              type="button"
              onClick={() => {
                setTerm("");
                setPage(1);
              }}
              aria-label="Clear search"
            >
              <X size={17} />
            </button>
          )}
        </label>

        <select
          value={category}
          onChange={(e) => {
            setCategory(e.target.value);
            setPage(1);
          }}
          aria-label="Filter by category"
        >
          <option value="">All categories</option>

          {categories.map((c, i) => (
            <option key={getCategoryId(c) ?? i} value={getCategoryId(c)}>
              {getCategoryName(c)}
            </option>
          ))}
        </select>

        <select
          value={sort}
          onChange={(e) => {
            setSort(e.target.value);
            setPage(1);
          }}
          aria-label="Sort products"
        >
          <option value="popular">Most popular</option>
          <option value="latest">Recently added</option>
        </select>
      </section>

      <div className="results-line">
        <span>
          {loading
            ? "Loading products..."
            : `${pagination.total || products.length} products found`}
        </span>

        <span>
          {sort === "popular" ? "Sorted by popularity" : "Sorted by newest"}
        </span>
      </div>

      {error ? (
        <EmptyState title="Unable to load products" message={error} />
      ) : loading ? (
        <div className="loading-state">Loading products...</div>
      ) : products.length ? (
        <div className="product-grid explore-product-grid">
          {products.map((p, i) => (
            <ProductCard key={p.id ?? p.slug ?? i} product={p} />
          ))}
        </div>
      ) : (
        <EmptyState
          title="No products found"
          message="Try another search or choose a different category."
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
