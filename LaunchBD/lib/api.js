const API = "/api/backend/api/v1";

const cache = new Map();
const pending = new Map();

let cacheVersion = 0;

function getCacheTime(path) {
  if (path.startsWith("/categories")) return 5 * 60 * 1000;
  if (path.startsWith("/products/search")) return 15 * 1000;
  if (path.startsWith("/products")) return 30 * 1000;
  return 0;
}

function clearCache() {
  cacheVersion++;
  cache.clear();
  pending.clear();
}

export async function apiRequest(path, options = {}) {
  const method = (options.method || "GET").toUpperCase();

  const isFormData =
    typeof FormData !== "undefined" && options.body instanceof FormData;

  const headers = {
    ...(!isFormData && options.body
      ? { "Content-Type": "application/json" }
      : {}),
    ...options.headers,
  };

  const canCache =
    method === "GET" &&
    !options.body &&
    !headers.Authorization &&
    !headers.authorization;

  const cacheTime = canCache ? getCacheTime(path) : 0;
  const cacheKey = path;

  if (cacheTime > 0) {
    const cached = cache.get(cacheKey);

    if (cached && Date.now() - cached.time < cacheTime) {
      return cached.data;
    }

    if (pending.has(cacheKey)) {
      return pending.get(cacheKey);
    }
  }

  const requestVersion = cacheVersion;

  const request = (async () => {
    const response = await fetch(`${API}${path}`, {
      ...options,
      headers,
      cache: "no-store",
    });

    let payload = null;
    const raw = await response.text();

    try {
      payload = raw ? JSON.parse(raw) : null;
    } catch {
      payload = raw;
    }

    if (!response.ok) {
      const message =
        payload?.error ||
        payload?.message ||
        `Request failed (${response.status})`;

      const error = new Error(message);
      error.status = response.status;
      throw error;
    }

    if (cacheTime > 0 && requestVersion === cacheVersion) {
      cache.set(cacheKey, {
        data: payload,
        time: Date.now(),
      });
    }

    return payload;
  })();

  if (cacheTime > 0) {
    pending.set(cacheKey, request);
  }

  try {
    return await request;
  } finally {
    if (cacheTime > 0 && pending.get(cacheKey) === request) {
      pending.delete(cacheKey);
    }

    if (["POST", "PUT", "PATCH", "DELETE"].includes(method)) {
      clearCache();
    }
  }
}

export function unwrapList(payload) {
  if (Array.isArray(payload)) return payload;
  if (Array.isArray(payload?.data)) return payload.data;
  if (Array.isArray(payload?.products)) return payload.products;
  if (Array.isArray(payload?.categories)) return payload.categories;
  if (Array.isArray(payload?.data?.products)) return payload.data.products;
  if (Array.isArray(payload?.data?.categories)) return payload.data.categories;
  return [];
}

export function unwrapOne(payload) {
  if (!payload) return null;
  if (payload.data && !Array.isArray(payload.data)) {
    if (payload.data.product) return payload.data.product;
    return payload.data;
  }
  if (payload.product) return payload.product;
  return payload;
}

export function getProductId(product) {
  return product?.id ?? product?.product_id;
}

export function getProductSlug(product) {
  return product?.slug ?? product?.product_slug ?? "";
}

export function getProductName(product) {
  return product?.name ?? product?.product_name ?? "Untitled product";
}

export function getProductTagline(product) {
  return product?.tagline ?? "";
}

export function getProductDescription(product) {
  return product?.description ?? "";
}

export function getProductLogo(product) {
  return product?.logo_url ?? product?.image_url ?? "";
}

export function getProductVotes(product) {
  return Number(product?.vote_count ?? product?.votes ?? 0);
}

export function getCategoryName(category) {
  return category?.name ?? category?.category_name ?? "Other";
}

export function getCategoryId(category) {
  return category?.id ?? category?.category_id;
}

export function paginationInfo(
  payload,
  fallbackPage = 1,
  fallbackLimit = 9,
  fallbackTotal = 0,
) {
  const p =
    payload?.pagination || payload?.meta || payload?.data?.pagination || {};

  return {
    page: Number(p.page ?? payload?.page ?? fallbackPage),
    limit: Number(p.limit ?? payload?.limit ?? fallbackLimit),
    total: Number(p.total ?? p.total_items ?? payload?.total ?? fallbackTotal),
    totalPages: Number(
      p.total_pages ?? p.totalPages ?? payload?.total_pages ?? 1,
    ),
  };
}

export function getVoterId() {
  if (typeof window === "undefined") return "";

  const key = "launchbd_voter_id";
  let id = window.localStorage.getItem(key);

  if (!id) {
    id =
      window.crypto?.randomUUID?.() ||
      `voter-${Date.now()}-${Math.random().toString(36).slice(2)}`;

    window.localStorage.setItem(key, id);
  }

  return id;
}

export function initials(name) {
  return (name || "L")
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((s) => s[0])
    .join("")
    .toUpperCase();
}
