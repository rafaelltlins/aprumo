using Xunit;

namespace Sample.Tests;

public class NameTests
{
    [Fact]
    [Trait("Spec", "001/FR-001")]
    public void Rejects_empty_name() { }

    [Fact]
    [Trait("Spec", "001/FR-002")]
    public void Accepts_valid_name() { }

    [Fact]
    [Trait("Spec", "001/FR-003")]
    public void Trims_name() { }
}
