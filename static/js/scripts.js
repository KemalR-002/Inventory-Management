const addItem = document.getElementById('addItem');
const formBox = document.getElementById('formBox');
addItem.addEventListener('click', () => {
    formBox.classList.toggle('hidden');
});

// Handle form submission
function submitForm(event) {
    event.preventDefault();

    const form = document.getElementById("itemForm");
    const formData = new FormData(form);

    fetch("/submit", {
        method: "POST",
        body: formData
    })
    .then(response => {
        if (!response.ok) {
            return response.text().then(t => { throw new Error(t || response.statusText); });
        }
        return response.json();
    })
    .then(data => {
        // Show success message
        alert(data.message || JSON.stringify(data));
        // Refresh the page to show the new item
        window.location.reload();
    })
    .catch(error => {
        alert("Error: " + error);
    });
};

// Show items from server and render in table
function loadItems() {
    fetch('/items')
    .then(response => {
        if (!response.ok) {
            return response.text().then(t => { throw new Error(t || response.statusText); });
        }
        return response.json();
    })
    .then(items => {
        const tableBody = document.getElementById('itemTableBody');
        // Clear existing rows
        tableBody.innerHTML = '';

        items.forEach((item, idx) => {
            const row = document.createElement('tr');
            row.dataset.index = idx; // Store index for reference

            const nameCell = document.createElement('td');
            nameCell.className = "px-5 py-5 border-b border-gray-200 bg-white text-sm";
            nameCell.textContent = item.itemName || item.Name || '';
            row.appendChild(nameCell);

            const categoryCell = document.createElement('td');
            categoryCell.className = "px-5 py-5 border-b border-gray-200 bg-white text-sm";
            categoryCell.textContent = item.itemCategory || item.Category || '';
            row.appendChild(categoryCell);

            const quantityCell = document.createElement('td');
            quantityCell.className = "px-5 py-5 border-b border-gray-200 bg-white text-sm";
            quantityCell.textContent = (item.itemQuantity ?? item.Quantity ?? '');
            row.appendChild(quantityCell);

            const priceCell = document.createElement('td');
            priceCell.className = "px-5 py-5 border-b border-gray-200 bg-white text-sm";
            const priceVal = (item.itemPrice ?? item.Price ?? '');
            priceCell.textContent = priceVal !== '' && !isNaN(Number(priceVal)) ? parseFloat(priceVal).toFixed(2) : '';
            row.appendChild(priceCell);

            const actionCell = document.createElement('td');
            actionCell.className = "px-5 py-5 border-b border-gray-200 bg-white text-sm";

            const editButton = document.createElement('button');
            editButton.className = "bg-blue-500 text-white px-3 py-1 rounded hover:bg-blue-600 mr-2";
            editButton.textContent = "Edit";
            editButton.addEventListener('click', () => {
                const newName = prompt("Enter new item name:", item.itemName ?? item.Name ?? '');
                if (newName === null) return; // User canceled
                const newCategory = prompt("Enter new category:", item.itemCategory ?? item.Category ?? '');
                if (newCategory === null) return;
                const newQuantity = prompt("Enter new quantity:", item.itemQuantity ?? item.Quantity ?? '');
                if (newQuantity === null) return;
                const newPrice = prompt("Enter new price:", item.itemPrice ?? item.Price ?? '');
                if (newPrice === null) return;

                const updatedItem = {
                    itemName: newName,
                    itemCategory: newCategory,
                    itemQuantity: Number(newQuantity) || 0,
                    itemPrice: Number(newPrice) || 0.0
                };

                fetch(`/items?id=${idx}`, {
                    method: 'PUT',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify(updatedItem)
                })
                .then(response => {
                    if (!response.ok) {
                        return response.text().then(t => { throw new Error(t || response.statusText); });
                    }
                    return response.json();
                })
                .then(() => {
                    loadItems(); // Refresh the table
                })
                .catch(err => {
                    alert("Failed to update item:" + (err.message || err));
                });
            });
            actionCell.appendChild(editButton);

            const deleteButton = document.createElement('button');
            deleteButton.className = "bg-red-500 text-white px-3 py-1 rounded hover:bg-red-600";
            deleteButton.textContent = "Delete";
            deleteButton.addEventListener('click', () => {
                if (!confirm("Are you sure you want to delete this item?")) return;

                fetch(`/items?id=${idx}`, {
                    method: 'DELETE'
                })
                .then(response => {
                    if (!response.ok){
                        return response.text().then(t => { throw new Error(t || response.statusText); });
                    }
                    loadItems(); // Refresh the table
                })
                .catch(err => {
                    alert("Failed to delete item:" + (err.message || err));
                });
            });
            actionCell.appendChild(deleteButton);

            row.appendChild(actionCell);

            tableBody.appendChild(row);
        });
    })
    .catch(error => {
        alert("Error loading items: " + error);
    });
}

// Load items when the page ready
document.addEventListener('DOMContentLoaded', loadItems);