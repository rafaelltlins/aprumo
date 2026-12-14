using Xunit;

namespace Sample.Tests;

public class NameTests
{
    [Fact]
    [Trait("Spec", "001/FR-001")]
    [Trait("Spec", "001/FR-099")]
    public void Rejects_empty_name() { }

    [Fact]
    [Trait("Spec", "001/FR-002")]
    [Trait("Spec", "001/FR-003")]
    public void Accepts_and_trims_name() { }
}
