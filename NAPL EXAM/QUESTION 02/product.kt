
data class Product(val name: String, val price: Double)

fun main() {

    val products = listOf(
        Product("Pen", 20.0),
        Product("Book", 150.0),
        Product("Bag", 600.0),
        Product("Bottle", 120.0)
    )

    // (a) Products costing more than 100
    val filteredProducts = products
        .filter { it.price > 100 }
        .map { it.name }

    println("Products costing more than 100:")
    println(filteredProducts)

    // (b) Sort products by price in ascending order
    val sortedProducts = products.sortedBy { it.price }

    println("\nProducts sorted by price:")
    sortedProducts.forEach { println(it.name) }

    // (c) Total price and most expensive product
    val total = products.sumOf { it.price }
    val expensive = products.maxByOrNull { it.price }

    println("\nTotal Price: $total")
    println("Most Expensive Product: ${expensive?.name}")

    // (d) Discount using Lambda
    val discount = { p: Double -> p * 0.9 }

    val discountedPrices = products.map { discount(it.price) }

    println("\nDiscounted Prices:")
    println(discountedPrices)
}
