"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { ArrowRight, Search, ChevronLeft, ChevronRight } from "lucide-react";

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

export default function HomePage() {
  const router = useRouter();

  const [products, setProducts] = useState([]);
  const [categories, setCategories] = useState([]);

  const [activeTab, setActiveTab] = useState("all");
  const [searchTerm, setSearchTerm] = useState("");

  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  // Load categories
  useEffect(() => {
    let cancelled = false;

    apiRequest("/categories")
      .then((response) => {
        if (!cancelled) {
          setCategories(unwrapList(response));
        }
      })
      .catch((e) => {
        if (!cancelled) {
          setError(e.message || "Could not load categories.");
        }
      });

    return () => {
      cancelled = true;
    };
  }, []);

  // Load products whenever tab or page changes
  useEffect(() => {
    let cancelled = false;

    async function loadProducts() {
      try {
        setLoading(true);
        setError("");

        let endpoint = `/products?page=${page}&limit=${PAGE_SIZE}`;

        if (activeTab === "popular") {
          endpoint += "&sort=popular";
        } else if (activeTab === "latest") {
          endpoint += "&sort=latest";
        }

        const response = await apiRequest(endpoint);

        if (cancelled) return;

        const list = unwrapList(response);
        const pagination = paginationInfo(
          response,
          page,
          PAGE_SIZE,
          list.length,
        );

        setProducts(list);
        setTotalPages(Math.max(1, pagination.totalPages));
      } catch (e) {
        if (!cancelled) {
          setError(e.message || "Could not load products.");
          setProducts([]);
          setTotalPages(1);
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    loadProducts();

    return () => {
      cancelled = true;
    };
  }, [activeTab, page]);

  function handleSearch(e) {
    e.preventDefault();

    const query = searchTerm.trim();

    router.push(query ? `/explore?q=${encodeURIComponent(query)}` : "/explore");
  }

  function handleTabChange(tab) {
    setActiveTab(tab);
    setPage(1);
  }

  function handlePrevious() {
    setPage((current) => Math.max(1, current - 1));
  }

  function handleNext() {
    setPage((current) => Math.min(totalPages, current + 1));
  }

  const sectionTitle =
    activeTab === "all"
      ? "All Products"
      : activeTab === "popular"
        ? "Popular Products"
        : "Recently Added";

  const sectionDescription =
    activeTab === "all"
      ? "Explore products launched by the community."
      : activeTab === "popular"
        ? "Products getting attention from the community."
        : "Discover the latest products launched.";

  return (
    <main className="homepage">
      {/* Hero Section */}
      <section className="home-hero container">
        <div className="home-hero-content">
          <h1>
            Discover. <span>Launch.</span> Grow.
          </h1>

          <p>Discover useful products built by makers.</p>

          <form className="hero-search" onSubmit={handleSearch}>
            <Search size={21} />

            <input
              type="search"
              placeholder="Search products, tools, ideas..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              aria-label="Search products"
            />

            <button type="submit" className="btn btn-primary">
              Search
            </button>
          </form>
        </div>
      </section>

      {/* Explore Your Interests */}
      <section className="container section category-section">
        <div className="section-heading">
          <div>
            <h2>Explore Your Interests</h2>
          </div>

          <Link className="text-link" href="/explore">
            All products <ArrowRight size={15} />
          </Link>
        </div>

        <nav className="category-navbar" aria-label="Product categories">
          <Link href="/explore" className="category-pill">
            All Products
          </Link>

          {categories.map((category, index) => (
            <Link
              href={`/explore?category_id=${getCategoryId(category)}`}
              key={getCategoryId(category) ?? index}
              className="category-pill"
            >
              {getCategoryName(category)}
            </Link>
          ))}
        </nav>
      </section>

      {/* Products Section */}
      <section className="container section home-products-section">
        <div className="section-heading home-products-heading">
          <div>
            <h2>{sectionTitle}</h2>
            <p className="muted">{sectionDescription}</p>
          </div>

          {activeTab === "popular" && (
            <Link className="text-link" href="/leaderboard">
              View leaderboard <ArrowRight size={15} />
            </Link>
          )}
        </div>

        {/* Product Tabs */}
        <div className="product-tabs" role="tablist">
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === "all"}
            className={`product-tab ${activeTab === "all" ? "active" : ""}`}
            onClick={() => handleTabChange("all")}
          >
            All Products
          </button>

          <button
            type="button"
            role="tab"
            aria-selected={activeTab === "popular"}
            className={`product-tab ${activeTab === "popular" ? "active" : ""}`}
            onClick={() => handleTabChange("popular")}
          >
            Popular Products
          </button>

          <button
            type="button"
            role="tab"
            aria-selected={activeTab === "latest"}
            className={`product-tab ${activeTab === "latest" ? "active" : ""}`}
            onClick={() => handleTabChange("latest")}
          >
            Recently Added
          </button>
        </div>

        {/* Products Grid */}
        {error ? (
          <EmptyState title="Could not load products" message={error} />
        ) : loading ? (
          <div className="loading-state">Loading products…</div>
        ) : products.length > 0 ? (
          <>
            <div className="product-grid home-popular-grid">
              {products.map((product, index) => (
                <ProductCard
                  key={product.id ?? product.slug ?? index}
                  product={product}
                />
              ))}
            </div>

            {/* Pagination */}
            <div className="homepage-pagination">
              <button
                type="button"
                onClick={handlePrevious}
                disabled={page <= 1 || loading}
              >
                <ChevronLeft size={17} />
                Previous
              </button>

              <span>
                Page <strong>{page}</strong> of <strong>{totalPages}</strong>
              </span>

              <button
                type="button"
                onClick={handleNext}
                disabled={page >= totalPages || loading}
              >
                Next
                <ChevronRight size={17} />
              </button>
            </div>
          </>
        ) : (
          <EmptyState
            title="No products found"
            message="There are no products in this section yet."
          />
        )}
      </section>

      {/* Submit Product CTA */}
      <section className="container cta-section">
        <div>
          <h2>Have a product to launch?</h2>
          <p>Share your product with the LaunchBD community.</p>
        </div>

        <Link href="/submit" className="btn btn-white">
          Submit Your Product <ArrowRight size={16} />
        </Link>
      </section>
    </main>
  );
}
