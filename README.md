# claude-fable-5-2 free

Local API harness and desktop profile for Anthropic's `claude-fable-5-2` reasoning model (`1M` context, `128K` output ceiling, adaptive thinking) aligned with `Claude Mythos 5.2` evaluation capabilities.

<img width="1300" height="867" alt="images1" src="https://github.com/user-attachments/assets/9a6ff67e-df2e-4415-bd12-50ef020764fb" />
<img width="1535" height="1024" alt="images2" src="https://github.com/user-attachments/assets/db61bd6c-3b02-4c26-9ef4-15279b36ccbd" />

*Primary desktop workspace layout*

---

### Rate Schedule & Speed Options

- Standard API: `$8.00` input / `$40.00` output per MTok (20% cut vs 5.1; `$0.20` cache reads).
- Batch API: `$4.00` input / `$20.00` output per MTok for asynchronous queues.
- Fast Mode (`speed: "fast"`): `$16.00` / `$80.00` per MTok delivering up to `2.5×` throughput.

<img width="299" height="168" alt="images3" src="https://github.com/user-attachments/assets/2f15ccab-904a-41d0-b478-95fe229db3af" />
<img width="1536" height="2048" alt="images4" src="https://github.com/user-attachments/assets/dabaf968-2a4d-411e-a068-d875f3e2afb4" />

---

### Coding & Reasoning Evaluations

Evaluated at `49.1%` on FrontierCode 2.0, `69.9%` on FrontierSWE v2, and `71.8` on the BenchLeader Index, generating tokens ~30% faster than the prior 5.1 release while sharing the underlying architecture of the gated Cyber/Life Sciences Mythos 5.2 track.

<img width="629" height="487" alt="images5" src="https://github.com/user-attachments/assets/beffc480-905a-451d-b998-18c39270f8b0" />
<img width="608" height="504" alt="images6" src="https://github.com/user-attachments/assets/6cb64b13-c16e-4463-8880-5dc97417a540" />

---

### Quick Request & Prefix Caching

Keep system prompts and tool definitions immutable mid-thread so cached adaptive-thinking prefixes remain valid:

```bash
curl https://api.anthropic.com/v1/messages \
  -H "content-type: application/json" \
  -d '{"model":"claude-fable-5-2","max_tokens":128000,"thinking":{"type":"adaptive"}}'
```

Estimate session spend locally via `go run ./cmd/fable-cost --in 250000 --out 18000 --tier fast`.

<img width="554" height="554" alt="images7" src="https://github.com/user-attachments/assets/580df468-54fa-479b-a841-1f4d41014740" />
