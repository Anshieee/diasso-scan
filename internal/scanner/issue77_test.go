package scanner

import "testing"

// Issue #77: the official Perplexity SDKs (PyPI "perplexityai", imported as
// "perplexity"; npm "@perplexity-ai/perplexity_ai") were not recognized, so a
// project calling Perplexity through its own SDK reported no AI provider.
func TestIssue77PerplexityOwnSDK(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"requirements.txt": "perplexityai\n",
		"main.py": "from perplexity import Perplexity\n\n" +
			"client = Perplexity()  # reads PERPLEXITY_API_KEY\n\n" +
			"response = client.responses.create(input=\"What changed in the latest stable Python release?\")\n" +
			"print(response.output_text)\n",
	})
	wantTiers(t, inv, map[string]string{"perplexity": TierCalled})

	inv, _ = scanTree(t, map[string]string{
		"package.json": "{\"dependencies\": {\"@perplexity-ai/perplexity_ai\": \"latest\"}}\n",
		"index.ts": "import Perplexity from '@perplexity-ai/perplexity_ai';\n\n" +
			"const client = new Perplexity(); // reads PERPLEXITY_API_KEY\n\n" +
			"const search = await client.search.create({ query: 'open source vector databases compared', max_results: 5 });\n" +
			"console.log(search.results);\n",
	})
	wantTiers(t, inv, map[string]string{"perplexity": TierCalled})

	// "perplexity" is also a common NLP metric name; using the word without the
	// SDK must not produce a Perplexity row.
	inv, _ = scanTree(t, map[string]string{
		"eval.py": "import math\n\n" +
			"def perplexity(loss):\n" +
			"    return math.exp(loss)\n\n" +
			"print(perplexity(2.3))\n",
	})
	if tierOf(inv, "perplexity") != "" {
		t.Errorf("NLP perplexity metric: got tier %q, want no row", tierOf(inv, "perplexity"))
	}
	// Importing a function named "perplexity" from an unrelated module is not
	// the Perplexity SDK either.
	inv, _ = scanTree(t, map[string]string{
		"metrics.py": "from evaluate import load\n\n" +
			"perplexity = load(\"perplexity\", module_type=\"metric\")\n" +
			"results = perplexity.compute(predictions=[\"hello\"], model_id=\"gpt2\")\n",
	})
	if tierOf(inv, "perplexity") != "" {
		t.Errorf("unrelated perplexity import: got tier %q, want no row", tierOf(inv, "perplexity"))
	}
}
