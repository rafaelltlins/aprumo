using Microsoft.VisualStudio.TestTools.UnitTesting;

[assembly: Parallelize(Workers = 2)]

namespace Billing.Tests
{
    namespace Invoices
    {
        [TestClass]
        public sealed class InvoiceTests
        {
            [TestMethod]
            [TestProperty("Spec", "003/FR-001")]
            [TestProperty(name: "Spec", value: "003/FR-002")]
            public void Totals() { }

            [DataTestMethod]
            [DataRow(1)]
            [TestPropertyAttribute("Spec", @"003/FR-003")]
            public void Rounds(int x) { }
        }
    }

    public record struct Money(decimal Amount);

    public enum Currency { [System.ComponentModel.Description("Euro")] Eur, Usd }
}
