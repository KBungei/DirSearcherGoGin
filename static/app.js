document.addEventListener("DOMContentLoaded", () => {
    const pathInput = document.getElementById("pathInput");
    const addPathBtn = document.getElementById("addPathBtn");
    const pathsList = document.getElementById("pathsList");
    const searchInput = document.getElementById("searchInput");
    const orderCheckbox = document.getElementById("orderCheckbox");
    const searchBtn = document.getElementById("searchBtn");
    const resultsList = document.getElementById("resultsList");
    const copyAllBtn = document.getElementById("copyAllBtn");
    const modal = document.getElementById("modal");
    const modalMessage = document.getElementById("modalMessage");

    function showModal(message) {
        modalMessage.textContent = message;
        modal.style.display = "block";
    }

    function hideModal() {
        modal.style.display = "none";
    }

    async function fetchRootPaths() {
        const res = await fetch("/paths");
        const data = await res.json();
        pathsList.innerHTML = "";
        data.forEach(p => {
            const li = document.createElement("li");
            li.textContent = p.path;
            pathsList.appendChild(li);
        });
    }

    async function addPath() {
        const path = pathInput.value.trim();
        if (!path) {
            alert("Please enter a directory path.");
            return;
        }
        showModal("Adding path and scanning...");
        const res = await fetch("/add-path", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ path })
        });
        const data = await res.json();
        if (res.ok) {
            await fetchRootPaths();
            pathInput.value = "";
        } else {
            alert(data.error || "Failed to add path");
        }
        hideModal();
    }

    async function searchPaths() {
        const query = searchInput.value.trim();
        if (!query) {
            alert("Please enter a search phrase.");
            return;
        }
        showModal("Searching...");
        const res = await fetch("/search", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ query, order: orderCheckbox.checked })
        });
        const data = await res.json();
        resultsList.innerHTML = "";
        data.forEach(path => {
            const li = document.createElement("li");
            li.textContent = path;

            const copyBtn = document.createElement("button");
            copyBtn.textContent = "Copy";
            copyBtn.className = "copy-btn";
            copyBtn.addEventListener("click", () => {
                navigator.clipboard.writeText(path);
            });

            li.appendChild(copyBtn);
            resultsList.appendChild(li);
        });
        hideModal();
    }

    copyAllBtn.addEventListener("click", () => {
        const allPaths = Array.from(resultsList.children).map(li => li.firstChild.textContent);
        if (allPaths.length > 0) {
            navigator.clipboard.writeText(allPaths.join("\n"));
            alert("All paths copied to clipboard.");
        }
    });

    addPathBtn.addEventListener("click", addPath);
    searchBtn.addEventListener("click", searchPaths);

    fetchRootPaths();

    // Poll scanning status every 2 seconds to show modal if scanning
    setInterval(async () => {
        const res = await fetch("/status");
        const status = await res.json();
        if (status.scanning) {
            showModal(status.message || "Scanning directories, please wait...");
        } else {
            hideModal();
        }
    }, 2000);
});
