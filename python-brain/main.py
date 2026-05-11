import os
import json
import pika
from dotenv import load_dotenv

def connect_rabbitmq(url: str):
    try:
        print("Подключение к RabbitMQ...")
        parameters = pika.URLParameters(url)
        connection = pika.BlockingConnection(parameters)
        channel = connection.channel()
        
        channel.queue_declare(queue="twitch_messages", durable=True) 
        
        print("Успешно подключено к RabbitMQ!")
        return connection, channel
    
    except Exception as e:
        print(f"Ошибка подключения к брокеру: {e}")
        return None, None

def load_url():
    dotenv_path = os.path.join(os.path.dirname(__file__), '..', '.env')
    load_dotenv(dotenv_path)
    
    rabbitmq_url = os.getenv("RABBITMQ_URL")
    if not rabbitmq_url:
        print("Переменная RABBITMQ_URL не найдена!")
        exit(1)
        
    return rabbitmq_url

def callback(ch, method, properties, body):
    try:
        msg_str = body.decode('utf-8')
        data = json.loads(msg_str)

        user = data.get('user')
        text = data.get('text')
        
        print(f"[Service-Brain] Получено: {user} написал '{text}'")
    except json.JSONDecodeError:
        print("Ошибка: Получено сообщение, но это не правильный JSON!")   
    except Exception as e:
        print(f"Ошибка при обработке сообщения: {e}")
    
    
if __name__ == "__main__":
    url = load_url()
    conn, ch = connect_rabbitmq(url)
    
    if ch:
        ch.basic_consume(queue="twitch_messages", on_message_callback=callback, auto_ack=True)
        
        print("Service-Brain запущен и ждет сообщений. Для выхода нажми Ctrl+C")
        try:
            ch.start_consuming()
        except KeyboardInterrupt:
            print("\nОстановка Service-Brain...")
            ch.stop_consuming()
            conn.close()
            print("Соединение закрыто.")