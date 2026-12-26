import React from "react";

interface Transaction {
  id: string;
  type: "created" | "transferred" | "listed" | "sold";
  assetName: string;
  timestamp: string;
  amount?: number;
  parties: string[];
}

export default function TransactionsPage() {
  const [transactions, setTransactions] = React.useState<Transaction[]>([]);
  const [filter, setFilter] = React.useState<string>("all");
  const [loading, setLoading] = React.useState(true);

  React.useEffect(() => {
    // Fetch transactions from API
    fetchTransactions();
  }, [filter]);

  const fetchTransactions = async () => {
    setLoading(true);
    try {
      const query = filter !== "all" ? `?type=${filter}` : "";
      const response = await fetch(`/api/transactions${query}`);
      const data = await response.json();
      setTransactions(data);
    } catch (error) {
      console.error("Failed to fetch transactions:", error);
    } finally {
      setLoading(false);
    }
  };

  const getTransactionIcon = (type: string) => {
    const icons: Record<string, string> = {
      created: "➕",
      transferred: "↔️",
      listed: "🏷️",
      sold: "💰",
    };
    return icons[type] || "📋";
  };

  return (
    <div className="transactions-page">
      <h1>Transaction History</h1>

      <div className="filters">
        <select value={filter} onChange={(e) => setFilter(e.target.value)}>
          <option value="all">All Transactions</option>
          <option value="created">Created</option>
          <option value="transferred">Transferred</option>
          <option value="listed">Listed</option>
          <option value="sold">Sold</option>
        </select>
      </div>

      {loading ? (
        <p>Loading transactions...</p>
      ) : transactions.length === 0 ? (
        <p>No transactions found</p>
      ) : (
        <div className="transaction-list">
          {transactions.map((tx) => (
            <div key={tx.id} className="transaction-item">
              <span className="icon">{getTransactionIcon(tx.type)}</span>
              <div className="details">
                <p className="asset">{tx.assetName}</p>
                <p className="type">{tx.type}</p>
              </div>
              <p className="timestamp">
                {new Date(tx.timestamp).toLocaleString()}
              </p>
              {tx.amount && <p className="amount">${tx.amount.toFixed(2)}</p>}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
