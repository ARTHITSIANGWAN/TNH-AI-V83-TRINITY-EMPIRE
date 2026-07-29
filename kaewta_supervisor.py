from flask import Flask, request, jsonify
import datetime

app = Flask(__name__)

@app.route('/process', methods=['POST'])
def process_task():
    data = request.json
    if not data:
        return jsonify({"status": "error", "message": "No data received"}), 400

    command_id = data.get("command_id")
    sender = data.get("sender")
    action = data.get("action")
    payload = data.get("payload", {})

    print(f"📩 [Kaewta Agent] Received Command ID: {command_id} from {sender}")
    print(f"🎬 Action: {action} | Payload: {payload}")

    # การประมวลผลฝั่ง Machine Learning / Analysis
    project_name = payload.get("project", "Unknown")
    analysis_result = f"Analysis for {project_name} completed successfully."

    return jsonify({
        "status": "completed",
        "command_id": command_id,
        "processed_by": "Kaewta-Supervisor-Python",
        "result": analysis_result,
        "timestamp": datetime.datetime.now().isoformat()
    })

if __name__ == '__main__':
    print("✨ Kaewta Python Agent active on http://127.0.0.1:5000...")
    app.run(host='127.0.0.1', port=5000)
  
