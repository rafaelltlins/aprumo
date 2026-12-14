using Xunit;

namespace Sample.Tests;

public class NameTests
{
    [Theory]
    [InlineData("")]
    [InlineData("   ")]
    [Trait("Spec", "001/FR-001")]
    public void Rejects_empty_name(string name) { }

    [Fact]
    [Trait("Spec", "001/FR-002")]
    [Trait("Spec", "001/FR-003")]
    public void Accepts_and_trims_name() { }
}
