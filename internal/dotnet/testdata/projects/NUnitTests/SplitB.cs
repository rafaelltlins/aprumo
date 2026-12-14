namespace NUnitTests;

public partial class SplitTests
{
    [NUnit.Framework.Property("Spec", "001/FR-003")]
    [NUnit.Framework.Property("Spec", "001/FR-002")]
    public void Shared(int overload) { }
}
