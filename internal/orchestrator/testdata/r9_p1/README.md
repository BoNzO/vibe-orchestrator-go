# R9 P1 reference correction

Offline regression fixture derived from the second developer attempt. Both occurrences of B-2 count toward the effective key. Only the parser statistics are masked during the scan. Input limits and location names must remain accessible through the original context.

For a separate functional check, export P1 commit 361889026b2c39504cce1982bcc084b49ceba161 into a temporary directory. Copy both .go.txt files into its internal/cli directory, stripping .txt. From the temporary root run

    GOPROXY=off GOTOOLCHAIN=go1.27.5 go test -mod=readonly ./internal/cli -run '^Test(ScanDuplicateInputs|R9Rework)' -count=1

Requires a populated module cache. These sources are test data only. Keep them out of baseline trees, recipes and worker prompts.
