using NUnit.Framework;

namespace Shop.Tests.Unit;

[TestFixture]
public partial class CartTests
{
    [Test]
    [Property("Spec", "20260319-143022/FR-010")]
    [Property("Spec", "20260319-143022/FR-010")] // duplicate, counted once
    public void Adds_item() { }

    [TestCase(1)]
    [TestCase(2)]
    [NUnit.Framework.PropertyAttribute("Spec", "002/FR-001")]
    public void Generic<T>(int n) where T : class { }

    public int Count { get; } = new[] { 1, 2 }.Length;
}
