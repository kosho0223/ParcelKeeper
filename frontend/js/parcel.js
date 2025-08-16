const API_URL = "http://localhost:8080/parcels";

document.addEventListener("DOMContentLoaded", () => {
  loadParcels();

  document.getElementById("parcelForm").addEventListener("submit", async (e) => {
    e.preventDefault();
    const name = document.getElementById("name").value;
    const sender = document.getElementById("sender").value;
    const arrivalAt = document.getElementById("arrival_at").value;

    const response = await fetch(API_URL, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        name,
        sender,
        arrival_at: arrivalAt
      })
    });

    if (response.ok) {
      loadParcels();
      e.target.reset();
    } else {
      alert("登録に失敗しました");
    }
  });
});

async function loadParcels() {
  const response = await fetch(API_URL);
  const parcels = await response.json();

  const tbody = document.getElementById("parcelTable");
  tbody.innerHTML = "";

  parcels.forEach(p => {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td>${p.id}</td>
      <td>${p.name}</td>
      <td>${p.sender}</td>
      <td>${p.arrival_at}</td>
      <td>${p.picked_up_at || "未受取"}</td>
      <td>${p.status ? "済" : "未"}</td>
      <td>
        <button onclick="markPickedUp(${p.id})">受取</button>
        <button onclick="deleteParcel(${p.id})">削除</button>
      </td>
    `;
    tbody.appendChild(tr);
  });
}

async function markPickedUp(id) {
  const now = new Date().toISOString().slice(0, 19).replace("T", " ");

  const response = await fetch(`${API_URL}/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      picked_up_at: now,
      status: true
    })
  });

  if (response.ok) {
    loadParcels();
  } else {
    alert("更新に失敗しました");
  }
}

async function deleteParcel(id) {
  const ok = confirm("この荷物を削除しますか？");
  if (!ok) return;

  const response = await fetch(`${API_URL}/${id}`, {
    method: "DELETE"
  });

  if (response.ok) {
    loadParcels();
  } else {
    alert("削除に失敗しました");
  }
}
