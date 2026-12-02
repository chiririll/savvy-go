-- name: ListEnvelopes :many
SELECT id, name, sort_order, closed_at FROM envelopes
WHERE id = COALESCE(sqlc.narg('id'), id)
ORDER BY sort_order, id;

-- name: NextEnvelopeOrder :one
SELECT COALESCE(MAX(sort_order), -1) + 1 FROM envelopes;

-- name: InsertEnvelope :execresult
INSERT INTO envelopes (name, sort_order, created_at, updated_at) VALUES (?,?,?,?);

-- name: UpdateEnvelope :exec
UPDATE envelopes SET name = ?, updated_at = ? WHERE id = ?;

-- name: SetEnvelopeClosed :exec
UPDATE envelopes SET closed_at = ?, updated_at = ? WHERE id = ?;

-- name: SetEnvelopeOrder :exec
UPDATE envelopes SET sort_order = ? WHERE id = ?;

-- name: DeleteEnvelope :exec
DELETE FROM envelopes WHERE id = ?;

-- name: ListEnvelopeTargets :many
SELECT t.envelope_id, t.currency_id, t.amount, c.decimals
FROM envelope_targets t JOIN currencies c ON c.id = t.currency_id
ORDER BY t.envelope_id, t.currency_id;

-- name: DeleteEnvelopeTargets :exec
DELETE FROM envelope_targets WHERE envelope_id = ?;

-- name: InsertEnvelopeTarget :exec
INSERT INTO envelope_targets (envelope_id, currency_id, amount) VALUES (?,?,?);

-- name: ListEnvelopeSources :many
SELECT envelope_id, account_id, position, cap
FROM envelope_sources ORDER BY envelope_id, position;

-- name: DeleteEnvelopeSources :exec
DELETE FROM envelope_sources WHERE envelope_id = ?;

-- name: InsertEnvelopeSource :exec
INSERT INTO envelope_sources (envelope_id, account_id, position, cap) VALUES (?,?,?,?);

-- name: CountEnvelopeTargetsForCurrency :one
SELECT COUNT(*) FROM envelope_targets WHERE currency_id = ?;
