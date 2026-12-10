# protonmail-mcp review guidance

For interactive PR reviews, use the `contrarian:contrarian` skill to challenge
material claims about correctness, integration, or safety at the exact commit
under review. In Claude Code, invoke `/contrarian:contrarian` with the relevant
local path. In Codex, select the `contrarian:contrarian` skill.

Keep this check to benign manual review using repository files and offline
fixtures. Record the commit SHA, the claim, a reproducible countercheck, its
result, and the limits of what you checked. If the skill is unavailable, run an
independent, bounded check and note the missing skill in your review. Follow
[CONTRIBUTING.md](CONTRIBUTING.md) and any required checks and approvals.
