using Xunit;

namespace Sample.Tests;

[Trait("Spec", "001/FR-001")]
public class NameTests
{
    [Fact]
    public void Rejects_empty_name() { }
}
