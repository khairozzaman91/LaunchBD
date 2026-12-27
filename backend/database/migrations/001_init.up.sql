
CREATE TABLE categories (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(120) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE products (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    slug VARCHAR(180) NOT NULL UNIQUE,
    website_url TEXT NOT NULL,
    tagline VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    logo_url TEXT NOT NULL,
    category_id BIGINT NOT NULL REFERENCES categories(id),
    creator_name VARCHAR(120),
    social_link TEXT,
    vote_count BIGINT NOT NULL DEFAULT 0 CHECK (vote_count >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE votes (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    voter_id VARCHAR(128) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_product_voter UNIQUE (product_id, voter_id)
);

CREATE INDEX idx_products_category_id
ON products(category_id);

CREATE INDEX idx_products_leaderboard
ON products(vote_count DESC, created_at ASC);

CREATE INDEX idx_votes_product_id
ON votes(product_id);

INSERT INTO categories (name, slug) VALUES
('AI & Machine Learning', 'ai-machine-learning'),
('Developer Tools', 'developer-tools'),
('Productivity', 'productivity'),
('Design', 'design'),
('Education', 'education'),
('Marketing', 'marketing'),
('Finance', 'finance'),
('Other', 'other');
