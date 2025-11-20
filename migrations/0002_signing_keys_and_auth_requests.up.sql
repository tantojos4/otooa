-- Add signing keys (jwks) storage and separate auth_requests table
-- This migration creates a persistent JWKS/signing key table and a
-- serialized auth_requests table where partial auth flow state is stored.

CREATE TABLE signing_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    kid VARCHAR(255) UNIQUE NOT NULL,
    key_type VARCHAR(50) NOT NULL,
    algorithm VARCHAR(50),
    is_active BOOLEAN DEFAULT TRUE,
    jwk JSONB NOT NULL,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        updated_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_signing_keys_kid ON signing_keys (kid);

-- auth_requests stores transient, serialized authorization request state
-- used by the provider and linked from authorization codes.
CREATE TABLE auth_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    request_id VARCHAR(512) UNIQUE NOT NULL,
    client_id UUID REFERENCES clients (id) ON DELETE CASCADE,
    user_id UUID REFERENCES users (id) ON DELETE CASCADE,
    redirect_uri TEXT,
    scopes TEXT,
    nonce VARCHAR(255),
    code_challenge VARCHAR(255),
    code_challenge_method VARCHAR(10),
    state VARCHAR(255),
    raw_request JSONB NOT NULL,
    expires_at TIMESTAMP
    WITH
        TIME ZONE NOT NULL,
        created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        updated_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_auth_requests_request_id ON auth_requests (request_id);

CREATE INDEX idx_auth_requests_expires_at ON auth_requests (expires_at);

-- Trigger to update updated_at on change
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE 'plpgsql';

CREATE TRIGGER update_signing_keys_updated_at BEFORE UPDATE ON signing_keys
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_auth_requests_updated_at BEFORE UPDATE ON auth_requests
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();