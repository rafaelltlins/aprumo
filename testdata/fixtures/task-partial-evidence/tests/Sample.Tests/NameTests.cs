using Xunit;

namespace Sample.Tests;

public class NameTests
{
    [Fact]
    [Trait("Spec", "001/FR-001")]
    [Trait("Spec", "001/FR-002")]
    public void Validates_name() { }

    [Fact]
    [Trait("Spec", "001/FR-003")]
    public void Trims_name() { }

    [Fact(Skip = "not ready")]
    [Trait("Spec", "001/FR-004")]
    public void Limits_length() { }
}
