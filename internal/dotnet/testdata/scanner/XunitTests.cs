// "Spec" in a comment: [Trait("Spec", "001/FR-900")] must be ignored.
using Xunit;

namespace App.Tests
{
    /* [Trait("Spec", "001/FR-901")] inside a block comment */
    public class NameTests
    {
        private const string Text = "[Trait(\"Spec\", \"001/FR-902\")]";
        private const string Verbatim = @"[Trait(""Spec"", ""001/FR-903"")]";
        private readonly string _interp = $"{Text} [Trait(\"Spec\", \"001/FR-904\")] {{literal}} {(Text.Length > 0 ? "}" : "{")}";
        private const string Raw = """
            [Trait("Spec", "001/FR-905")]
            """;
        private const char Quote = '"';

#region tests
        [Fact]
        [Trait("Spec", "001/FR-001")]
        public void Rejects_empty_name()
        {
            var s = "}"; // a brace inside a string must not close the class
            Assert.NotNull(s);
        }
#endregion

        [Theory, Trait("Spec", "001/FR-002"), Xunit.Trait("Spec", "001/FR-003")]
        [InlineData("a")]
        public void Accepts_valid_name(string name) { }

        [Fact]
        [TraitAttribute("Spec", "FR-004")]
        public void Malformed_link() { }

        [Fact]
        [Trait("Category", "Slow")]
        public void Not_linked() { }

        public class Nested
        {
            [Fact]
            [global::Xunit.Trait("Spec", "001/FR-005")]
            public async Task Inner_test() { await Task.CompletedTask; }
        }
    }
}
