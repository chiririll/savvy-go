<p align="center">
  <img src="docs/images/logo-dark.svg#gh-light-mode-only" alt="Go Savvy" width="120">
  <img src="docs/images/logo-light.svg#gh-dark-mode-only" alt="Go Savvy" width="120">
</p>

<h1 align="center">Go Savvy</h1>

<p align="center">
  Selfhosted expense tracker with full multi-currency support and shared spaces. Re-written in go.
</p>

<p align="center">
<a href="https://hub.docker.com/r/chiririll/savvy-go"><img src="https://img.shields.io/docker/v/chiririll/savvy-go?style=for-the-badge&logo=docker&logoColor=white" alt="Docker"></a>
<a href="https://github.com/chiririll/savvy-go/releases/latest"><img src="https://img.shields.io/github/v/release/chiririll/savvy-go?style=for-the-badge&logo=github" alt="Version"></a>
<img src="https://img.shields.io/badge/99%25-Vibe_Coded-D97757?style=for-the-badge&logo=claude&logoColor=white" alt="99% Vibe Coded">
<img src="https://img.shields.io/github/license/chiririll/savvy-go?style=for-the-badge" alt="License">
</p>

<p align="center">
A Go rewrite of <a href="https://github.com/truenormis/savvy"><b>Savvy</b></a> by <a href="https://github.com/truenormis">truenormis</a>
</p>

---

<p align="center">
  <img src="docs/images/screenshot.jpg" alt="Go Savvy Screenshot" width="1920">
</p>

## ⚡ Quick Start

```bash
docker run -d -p 8080:80 -v savvy-go-data:/data chiririll/savvy-go
```

Open http://localhost:8080 and create your account. For Docker Compose, reverse proxies and the Debian package, see [Deployment](docs/deployment.md).

## ✨ Features

- **Multi-currency** — any fiat or crypto, transfers between them, rates updated automatically
- **Spaces** — separate books for yourself, your family or a project, each with its own accounts, categories and base currency
- **Sharing** — invite people to a space as admin, editor or viewer
- **Split payments** — pay one bill with cash and card, or in euros with the change back in dinars
- **Transfers between spaces** — send money from one linked space to another, each side in its own currency
- **Recurring transactions** — scheduled payments (daily, weekly, monthly, yearly)
- **Automation rules** — auto-categorize transactions based on conditions
- **Budgets and debts** — limits with progress, loans and borrowings with payment history
- **Envelopes** — mark money in your accounts for a goal, per currency, filled by priority
- **Categories & tags** — flexible organization
- **Rich analytics** — Sankey diagrams, heatmaps, net worth tracking, expense pace
- **CSV import** — import transactions from bank exports with duplicate detection
- **Backups** — signed backups of each space and of the whole server, restore or import as a new space
- **Sign-in** — passwords, two-factor (TOTP), passkeys and single sign-on (OIDC)
- **API** — tokens for scripts and other apps, with an OpenAPI reference
- **MCP** — connect AI assistant to ask about your spending or let it edit or configure your space
- **Localization** — support of several languages

<p align="center">
  <img src="docs/images/report.jpg" alt="Go Savvy Reports" width="1920">
</p>

## 📱 Mobile-Friendly

Fully responsive design built with ShadCN/UI — track expenses from your phone right after purchase.

<p align="center">
  <img src="docs/images/mobile.jpg" alt="Mobile Dashboard" width="1920">
</p>

## 📚 Documentation

- [Spaces and roles](docs/spaces.md) — spaces, server and space roles, invitations, linked spaces and transfers
- [Split payments](docs/split-payments.md) — one purchase paid with several accounts or currencies, change, several categories
- [Transactions](docs/transactions.md) — search field, filters, the `/` palette and its keywords, the form, recurring transactions
- [Reports](docs/reports.md) — read the spending activity calendar
- [Accounts and reconciliation](docs/accounts.md) — the Accounts tabs, inactive accounts, reconciling balances
- [Envelopes](docs/envelopes.md) — money in your accounts marked for a goal, how it is filled, API and MCP
- [Deployment](docs/deployment.md) — Docker Compose, first run, configuration, reverse proxies, health checks, Kubernetes, packages, updating
- [Email and security](docs/email-and-security.md) — email setup, confirmation, password links, rate limits, two-factor lockout
- [Data and backups](docs/data-and-backups.md) — the data directory, the signing key, backups and upgrading from the Laravel version
- [API](docs/api.md) — tokens, endpoints and the OpenAPI reference
- [MCP](docs/mcp.md) — connect AI assistant to your data
- [Development](docs/development.md) — running from source and how the app is built

## 🔒 Privacy

Your data stays with you: SQLite databases in one data volume, no external services required. Server admins see only the names, sizes and members of other people's spaces, never their finances, and their actions on a space are logged for that space's admins.

## 🛠 Stack

Go • SQLite • React (Vite) • Docker • ShadCN/UI • Tailwind CSS

## 📄 License

[MIT](LICENSE)

---

<p align="center">
  Made with ❤️ for people who want control over their finances
</p>
