# reply-rate-by-step

A tiny Go library, command-line tool and container image that shows which step of an [outbound sales](https://www.onegtmlab.dev/glossary/outbound-sales)
sequence earns the replies. From a CSV with one row per step (messages sent, replies, optional positive replies) it prints the reply rate
of each step with a 95% Wilson range, the positive count and each step's share of all replies. Offline, standard library only.
Built by [OneGTMLab](https://www.onegtmlab.dev/glossary/outbound-sales) (GTM engineering for B2B teams).

## Use

```csv
step,sent,replies,positive
1,500,20,8
2,480,12,5
3,450,6,1
```

```bash
go install github.com/jaizendra-netizen/reply-rate-by-step/cmd/reply-rate-by-step@latest
reply-rate-by-step steps.csv
```

```
step     sent  replies reply_rate 95% range         positive share_replies
1         500       20       4.0% 2.6% to 6.1%             8         52.6%
2         480       12       2.5% 1.4% to 4.3%             5         31.6%
3         450        6       1.3% 0.6% to 2.9%             1         15.8%
ALL      1430       38       2.7% 1.9% to 3.6%            14        100.0%
```

```bash
docker run --rm -i quay.io/onegtmlab/reply-rate-by-step:1.0.0 < steps.csv
```

Rows with the same step name are added together, steps are shown in numeric order, and the ALL row appears when there is more than one step. Replies above
sent, positive above replies or a non-number stop with an error and exit code 1. The range is the Wilson score interval, so a step with few sends shows a wide range.
See the [outbound sales glossary entry](https://www.onegtmlab.dev/glossary/outbound-sales) for how sequences are built.

## Test

```bash
go test ./...
```

MIT licence.
