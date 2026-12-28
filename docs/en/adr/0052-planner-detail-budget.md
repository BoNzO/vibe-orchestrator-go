# ADR 0052 — Allocate planner detail space within the task limit

Implemented 2026-12-28. Applies prospectively to I190, I196 and I254.

R18 stopped on the third response for the first detail chunk. The final error
reported a 443-character description against 400. The two retry prompts
requested named criteria but repeated guidance for the original list format.
The evidence does not establish that the earlier responses exceeded 400
or that the final task would fit the combined limit.

Allow up to 512 Unicode code points for a description in both representations
and the assembled plan. At that maximum, 388 remain for criteria out of 900.
Keep one to four criteria of up to 160 each. Aim for 240 and 100 respectively
to leave generation headroom. The named retry format keeps the original
two retries and sanitizes feedback. Never truncate or drop requirements.

The 512 limit provides bounded headroom above the observed case. It is not
a measured percentile. Unicode can cost several bytes per code point, so
the independent pre-approval and pre-launch byte checks remain mandatory.
No prior verdict changes. Regression inputs reproduce lengths with synthetic text.
