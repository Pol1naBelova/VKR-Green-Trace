import {
  YMaps,
  Map,
  Placemark,
  ZoomControl,
  GeolocationControl,
} from "@pbe/react-yandex-maps";

import styles from "./PointLocationPicker.module.scss";

type Props = {
  latitude: number | null;
  longitude: number | null;
  onChange: (coords: { latitude: number; longitude: number }) => void;
};

const defaultCenter: [number, number] = [55.7558, 37.6176];

export function PointLocationPicker({ latitude, longitude, onChange }: Props) {
  const hasMarker = latitude !== null && longitude !== null;

  const center: [number, number] = hasMarker
    ? [Number(latitude), Number(longitude)]
    : defaultCenter;

  return (
    <div className={styles.wrapper}>
      <p className={styles.hint}>
        Нажмите на карту, чтобы отметить расположение пункта приема.
      </p>

      <div className={styles.mapBox}>
        <YMaps
          query={{
            apikey: import.meta.env.VITE_YANDEX_MAPS_API_KEY,
            lang: "ru_RU",
          }}
        >
          <Map
            defaultState={{
              center,
              zoom: 11,
            }}
            width="100%"
            height="100%"
            className={styles.map}
            onClick={(event: any) => {
              const coords = event.get("coords");

              if (!coords) return;

              onChange({
                latitude: Number(coords[0].toFixed(7)),
                longitude: Number(coords[1].toFixed(7)),
              });
            }}
          >
            <ZoomControl />
            <GeolocationControl />

            {hasMarker && (
              <Placemark
                geometry={[Number(latitude), Number(longitude)]}
                options={{
                  preset: "islands#greenDotIcon",
                }}
              />
            )}
          </Map>
        </YMaps>
      </div>
    </div>
  );
}
